// =============================================================================
// Workspace Controller - The Heart of the Operator
// =============================================================================
//
// PURPOSE:
// This controller watches for Workspace custom resources and ensures the
// actual state matches the desired state. When a user creates a Workspace CR,
// this controller creates the Pod, Service, and Ingress.
//
// HOW IT WORKS:
// 1. Watch for Workspace events (create, update, delete)
// 2. For each event, run the Reconcile function
// 3. Reconcile creates/updates/deletes child resources (Pod, Service, Ingress)
// 4. Update the Workspace status
//
// EXPRESS.JS EQUIVALENT:
// Think of this like an event handler in Node.js:
//   eventEmitter.on('workspaceCreated', async (workspace) => {
//     await createPod(workspace);
//     await createService(workspace);
//     await createIngress(workspace);
//     await updateStatus(workspace, 'Running');
//   });
//
// KEY CONCEPT - RECONCILIATION LOOP:
// Unlike traditional event handlers that run once, Reconcile can be called
// multiple times. It must be IDEMPOTENT - running it multiple times should
// produce the same result. This is what makes Kubernetes self-healing!
//
// =============================================================================

package controllers

import (
	"context"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	devopseev1alpha1 "github.com/devopsee/workspace-operator/api/v1alpha1"
)

// =============================================================================
// CONSTANTS
// =============================================================================

const (
	// FinalizerName is the finalizer we add to Workspaces
	// Finalizers prevent deletion until we clean up child resources
	FinalizerName = "workspace.devopsee.io/finalizer"

	// Domain for ingress URLs
	IngressDomain = "127.0.0.1.nip.io"
)

// =============================================================================
// WORKSPACE RECONCILER
// =============================================================================

// WorkspaceReconciler reconciles a Workspace object
// This is the main struct that implements the reconciliation logic
type WorkspaceReconciler struct {
	// Client is used to interact with the Kubernetes API
	// Similar to a database client in traditional apps
	client.Client

	// Scheme is used for serialization/deserialization
	Scheme *runtime.Scheme
}

// =============================================================================
// RBAC PERMISSIONS
// =============================================================================
// These comments generate the RBAC rules for the operator
// They define what Kubernetes resources the operator can access

//+kubebuilder:rbac:groups=devopsee.io,resources=workspaces,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=devopsee.io,resources=workspaces/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=devopsee.io,resources=workspaces/finalizers,verbs=update
//+kubebuilder:rbac:groups=core,resources=pods,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=core,resources=services,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=networking.k8s.io,resources=ingresses,verbs=get;list;watch;create;update;patch;delete

// =============================================================================
// RECONCILE - The Main Logic
// =============================================================================

// Reconcile is the main entry point for the controller
// It's called whenever a Workspace is created, updated, or deleted
//
// EXPRESS.JS EQUIVALENT:
//
//	app.all('/workspaces/:name', async (req, res) => {
//	  const workspace = await db.findByName(req.params.name);
//	  if (!workspace) return res.status(404);
//	  await ensureResources(workspace);
//	  res.json(workspace);
//	});
func (r *WorkspaceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)
	logger.Info("=== Reconciling Workspace ===", "name", req.Name, "namespace", req.Namespace)

	// -------------------------------------------------------------------------
	// STEP 1: Fetch the Workspace resource
	// -------------------------------------------------------------------------
	workspace := &devopseev1alpha1.Workspace{}
	err := r.Get(ctx, req.NamespacedName, workspace)
	if err != nil {
		if errors.IsNotFound(err) {
			// Workspace was deleted, nothing to do
			logger.Info("Workspace not found, probably deleted")
			return ctrl.Result{}, nil
		}
		logger.Error(err, "Failed to get Workspace")
		return ctrl.Result{}, err
	}

	// -------------------------------------------------------------------------
	// STEP 2: Handle deletion (if workspace is being deleted)
	// -------------------------------------------------------------------------
	if !workspace.DeletionTimestamp.IsZero() {
		logger.Info("Workspace is being deleted, cleaning up")
		return r.handleDeletion(ctx, workspace)
	}

	// -------------------------------------------------------------------------
	// STEP 3: Add finalizer if not present
	// -------------------------------------------------------------------------
	// Finalizers ensure we can clean up child resources before the Workspace
	// is fully deleted
	if !controllerutil.ContainsFinalizer(workspace, FinalizerName) {
		logger.Info("Adding finalizer")
		controllerutil.AddFinalizer(workspace, FinalizerName)
		if err := r.Update(ctx, workspace); err != nil {
			return ctrl.Result{}, err
		}
		// Requeue to continue reconciliation
		return ctrl.Result{Requeue: true}, nil
	}

	// -------------------------------------------------------------------------
	// STEP 4: Set initial status if not set
	// -------------------------------------------------------------------------
	if workspace.Status.Phase == "" {
		workspace.Status.Phase = devopseev1alpha1.WorkspacePhasePending
		workspace.Status.Message = "Workspace is being created"
		if err := r.Status().Update(ctx, workspace); err != nil {
			return ctrl.Result{}, err
		}
	}

	// -------------------------------------------------------------------------
	// STEP 5: Ensure Pod exists
	// -------------------------------------------------------------------------
	logger.Info("Ensuring Pod exists")
	pod, err := r.ensurePod(ctx, workspace)
	if err != nil {
		logger.Error(err, "Failed to ensure Pod")
		r.updateStatus(ctx, workspace, devopseev1alpha1.WorkspacePhaseFailed, "Failed to create Pod: "+err.Error())
		return ctrl.Result{}, err
	}

	// -------------------------------------------------------------------------
	// STEP 6: Ensure Service exists
	// -------------------------------------------------------------------------
	logger.Info("Ensuring Service exists")
	if err := r.ensureService(ctx, workspace); err != nil {
		logger.Error(err, "Failed to ensure Service")
		r.updateStatus(ctx, workspace, devopseev1alpha1.WorkspacePhaseFailed, "Failed to create Service: "+err.Error())
		return ctrl.Result{}, err
	}

	// -------------------------------------------------------------------------
	// STEP 7: Ensure Ingress exists
	// -------------------------------------------------------------------------
	logger.Info("Ensuring Ingress exists")
	if err := r.ensureIngress(ctx, workspace); err != nil {
		logger.Error(err, "Failed to ensure Ingress")
		r.updateStatus(ctx, workspace, devopseev1alpha1.WorkspacePhaseFailed, "Failed to create Ingress: "+err.Error())
		return ctrl.Result{}, err
	}

	// -------------------------------------------------------------------------
	// STEP 8: Update status based on Pod state
	// -------------------------------------------------------------------------
	if pod != nil {
		r.updateStatusFromPod(ctx, workspace, pod)
	}

	logger.Info("=== Reconciliation complete ===", "phase", workspace.Status.Phase)
	return ctrl.Result{}, nil
}

// =============================================================================
// ENSURE POD - Create or update the workspace Pod
// =============================================================================

func (r *WorkspaceReconciler) ensurePod(ctx context.Context, workspace *devopseev1alpha1.Workspace) (*corev1.Pod, error) {
	logger := log.FromContext(ctx)
	podName := workspace.Name

	// Check if Pod already exists
	existingPod := &corev1.Pod{}
	err := r.Get(ctx, types.NamespacedName{Name: podName, Namespace: workspace.Namespace}, existingPod)

	if err == nil {
		// Pod exists, return it
		logger.Info("Pod already exists", "pod", podName)
		return existingPod, nil
	}

	if !errors.IsNotFound(err) {
		return nil, err
	}

	// Pod doesn't exist, create it
	logger.Info("Creating new Pod", "pod", podName, "image", workspace.GetImage())

	pod := r.buildPod(workspace)

	// Set owner reference - when Workspace is deleted, Pod is also deleted
	if err := controllerutil.SetControllerReference(workspace, pod, r.Scheme); err != nil {
		return nil, err
	}

	if err := r.Create(ctx, pod); err != nil {
		return nil, err
	}

	logger.Info("Pod created successfully", "pod", podName)
	return pod, nil
}

// buildPod constructs the Pod spec for a workspace
// Uses lightweight images without code-server (pulls from Docker Hub)
func (r *WorkspaceReconciler) buildPod(workspace *devopseev1alpha1.Workspace) *corev1.Pod {
	labels := r.getLabels(workspace)

	// Build environment variables
	env := []corev1.EnvVar{
		{Name: "WORKSPACE_ID", Value: workspace.Name},
		{Name: "USER_ID", Value: workspace.Spec.UserID},
		{Name: "TERM", Value: "xterm-256color"},
	}

	// Add custom env vars from spec
	for _, e := range workspace.Spec.Env {
		env = append(env, corev1.EnvVar{Name: e.Name, Value: e.Value})
	}

	// Add git URL if specified
	if workspace.Spec.GitURL != "" {
		env = append(env, corev1.EnvVar{Name: "GIT_URL", Value: workspace.Spec.GitURL})
		env = append(env, corev1.EnvVar{Name: "GIT_BRANCH", Value: workspace.Spec.GitBranch})
	}

	// Get template-specific probes
	readinessProbe, livenessProbe := r.getProbesForTemplate(workspace.Spec.Template)

	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      workspace.Name,
			Namespace: workspace.Namespace,
			Labels:    labels,
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{
				{
					Name:            "workspace",
					Image:           workspace.GetImage(),
					ImagePullPolicy: corev1.PullIfNotPresent, // Pull from Docker Hub
					Ports: []corev1.ContainerPort{
						{Name: "app-3000", ContainerPort: 3000, Protocol: corev1.ProtocolTCP},
						{Name: "app-4000", ContainerPort: 4000, Protocol: corev1.ProtocolTCP},
						{Name: "app-5000", ContainerPort: 5000, Protocol: corev1.ProtocolTCP},
						{Name: "app-5173", ContainerPort: 5173, Protocol: corev1.ProtocolTCP},
						{Name: "app-8000", ContainerPort: 8000, Protocol: corev1.ProtocolTCP},
						{Name: "app-8080", ContainerPort: 8080, Protocol: corev1.ProtocolTCP},
					},
					Env: env,
					Resources: corev1.ResourceRequirements{
						Requests: corev1.ResourceList{
							corev1.ResourceCPU:    resource.MustParse(workspace.GetCPU()),
							corev1.ResourceMemory: resource.MustParse(workspace.GetMemory()),
						},
						Limits: corev1.ResourceList{
							corev1.ResourceCPU:    resource.MustParse("2"),
							corev1.ResourceMemory: resource.MustParse("4Gi"),
						},
					},
					ReadinessProbe: readinessProbe,
					LivenessProbe:  livenessProbe,
				},
			},
			RestartPolicy: corev1.RestartPolicyAlways,
		},
	}
}

// getProbesForTemplate returns appropriate probes based on the workspace template.
// Template containers (react, express, etc.) run their own servers and need TCP probes.
// Base containers (nodejs, python, etc.) run sleep infinity and need exec probes.
func (r *WorkspaceReconciler) getProbesForTemplate(template string) (*corev1.Probe, *corev1.Probe) {
	switch template {
	case "react":
		// React (Vite) runs on port 5173
		return r.tcpProbe(5173, 15, 15), r.tcpProbe(5173, 30, 30)

	case "express", "node-express":
		// Express runs on port 3000
		return r.tcpProbe(3000, 10, 10), r.tcpProbe(3000, 20, 30)

	case "flask", "python-flask":
		// Flask runs on port 5000
		return r.tcpProbe(5000, 10, 10), r.tcpProbe(5000, 20, 30)

	case "fastapi", "python-fastapi":
		// FastAPI runs on port 8000
		return r.tcpProbe(8000, 10, 10), r.tcpProbe(8000, 20, 30)

	case "nextjs":
		// Next.js runs on port 3000
		return r.tcpProbe(3000, 20, 15), r.tcpProbe(3000, 30, 30)

	default:
		// Base images (nodejs, python, go, rust) run sleep infinity
		// Use exec probe to check if sleep process is running
		return &corev1.Probe{
				ProbeHandler: corev1.ProbeHandler{
					Exec: &corev1.ExecAction{
						Command: []string{"pgrep", "-x", "sleep"},
					},
				},
				InitialDelaySeconds: 5,
				PeriodSeconds:       10,
			}, &corev1.Probe{
				ProbeHandler: corev1.ProbeHandler{
					Exec: &corev1.ExecAction{
						Command: []string{"pgrep", "-x", "sleep"},
					},
				},
				InitialDelaySeconds: 10,
				PeriodSeconds:       30,
			}
	}
}

// tcpProbe creates a TCP socket probe for the given port
func (r *WorkspaceReconciler) tcpProbe(port int32, initialDelay int32, period int32) *corev1.Probe {
	return &corev1.Probe{
		ProbeHandler: corev1.ProbeHandler{
			TCPSocket: &corev1.TCPSocketAction{
				Port: intstr.FromInt32(port),
			},
		},
		InitialDelaySeconds: initialDelay,
		PeriodSeconds:       period,
		TimeoutSeconds:      5,
		FailureThreshold:    6, // Allow some failures during startup
	}
}

// =============================================================================
// ENSURE SERVICE - Create or update the workspace Service
// =============================================================================

func (r *WorkspaceReconciler) ensureService(ctx context.Context, workspace *devopseev1alpha1.Workspace) error {
	logger := log.FromContext(ctx)
	svcName := workspace.Name + "-svc"

	// Check if Service already exists
	existingSvc := &corev1.Service{}
	err := r.Get(ctx, types.NamespacedName{Name: svcName, Namespace: workspace.Namespace}, existingSvc)

	if err == nil {
		logger.Info("Service already exists", "service", svcName)
		return nil
	}

	if !errors.IsNotFound(err) {
		return err
	}

	// Create new Service
	logger.Info("Creating new Service", "service", svcName)

	svc := r.buildService(workspace)
	if err := controllerutil.SetControllerReference(workspace, svc, r.Scheme); err != nil {
		return err
	}

	return r.Create(ctx, svc)
}

func (r *WorkspaceReconciler) buildService(workspace *devopseev1alpha1.Workspace) *corev1.Service {
	labels := r.getLabels(workspace)

	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      workspace.Name + "-svc",
			Namespace: workspace.Namespace,
			Labels:    labels,
		},
		Spec: corev1.ServiceSpec{
			Type:     corev1.ServiceTypeClusterIP,
			Selector: labels,
			Ports: []corev1.ServicePort{
				{
					Name:       "app-3000",
					Port:       3000,
					TargetPort: intstr.FromInt(3000),
					Protocol:   corev1.ProtocolTCP,
				},
				{
					Name:       "app-4000",
					Port:       4000,
					TargetPort: intstr.FromInt(4000),
					Protocol:   corev1.ProtocolTCP,
				},
				{
					Name:       "app-5000",
					Port:       5000,
					TargetPort: intstr.FromInt(5000),
					Protocol:   corev1.ProtocolTCP,
				},
				{
					Name:       "app-5173",
					Port:       5173,
					TargetPort: intstr.FromInt(5173),
					Protocol:   corev1.ProtocolTCP,
				},
				{
					Name:       "app-8000",
					Port:       8000,
					TargetPort: intstr.FromInt(8000),
					Protocol:   corev1.ProtocolTCP,
				},
				{
					Name:       "app-8080",
					Port:       8080,
					TargetPort: intstr.FromInt(8080),
					Protocol:   corev1.ProtocolTCP,
				},
			},
		},
	}
}

// =============================================================================
// ENSURE INGRESS - Create or update the workspace Ingress
// =============================================================================

func (r *WorkspaceReconciler) ensureIngress(ctx context.Context, workspace *devopseev1alpha1.Workspace) error {
	logger := log.FromContext(ctx)
	ingressName := workspace.Name + "-ing"

	// Check if Ingress already exists
	existingIngress := &networkingv1.Ingress{}
	err := r.Get(ctx, types.NamespacedName{Name: ingressName, Namespace: workspace.Namespace}, existingIngress)

	if err == nil {
		logger.Info("Ingress already exists", "ingress", ingressName)
		return nil
	}

	if !errors.IsNotFound(err) {
		return err
	}

	// Create new Ingress
	logger.Info("Creating new Ingress", "ingress", ingressName)

	ingress := r.buildIngress(workspace)
	if err := controllerutil.SetControllerReference(workspace, ingress, r.Scheme); err != nil {
		return err
	}

	return r.Create(ctx, ingress)
}

// ExposedPorts defines the ports we expose via Ingress
var ExposedPorts = []int32{3000, 4000, 5000, 5173, 8000, 8080}

func (r *WorkspaceReconciler) buildIngress(workspace *devopseev1alpha1.Workspace) *networkingv1.Ingress {
	labels := r.getLabels(workspace)
	pathType := networkingv1.PathTypePrefix
	ingressClassName := "nginx"
	serviceName := workspace.Name + "-svc"

	// Build Ingress rules for each port
	rules := make([]networkingv1.IngressRule, 0, len(ExposedPorts)+1)

	// Main workspace URL (defaults to port 3000)
	mainHost := fmt.Sprintf("ws-%s.%s", workspace.Name, IngressDomain)
	rules = append(rules, networkingv1.IngressRule{
		Host: mainHost,
		IngressRuleValue: networkingv1.IngressRuleValue{
			HTTP: &networkingv1.HTTPIngressRuleValue{
				Paths: []networkingv1.HTTPIngressPath{
					{
						Path:     "/",
						PathType: &pathType,
						Backend: networkingv1.IngressBackend{
							Service: &networkingv1.IngressServiceBackend{
								Name: serviceName,
								Port: networkingv1.ServiceBackendPort{
									Number: 3000, // Default to port 3000
								},
							},
						},
					},
				},
			},
		},
	})

	// Port-specific URLs (e.g., 3000-ws-xxx.127.0.0.1.nip.io)
	for _, port := range ExposedPorts {
		portHost := fmt.Sprintf("%d-ws-%s.%s", port, workspace.Name, IngressDomain)
		rules = append(rules, networkingv1.IngressRule{
			Host: portHost,
			IngressRuleValue: networkingv1.IngressRuleValue{
				HTTP: &networkingv1.HTTPIngressRuleValue{
					Paths: []networkingv1.HTTPIngressPath{
						{
							Path:     "/",
							PathType: &pathType,
							Backend: networkingv1.IngressBackend{
								Service: &networkingv1.IngressServiceBackend{
									Name: serviceName,
									Port: networkingv1.ServiceBackendPort{
										Number: port,
									},
								},
							},
						},
					},
				},
			},
		})
	}

	return &networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{
			Name:      workspace.Name + "-ing",
			Namespace: workspace.Namespace,
			Labels:    labels,
			Annotations: map[string]string{
				"nginx.ingress.kubernetes.io/proxy-body-size":    "50m",
				"nginx.ingress.kubernetes.io/proxy-read-timeout": "3600",
				"nginx.ingress.kubernetes.io/proxy-send-timeout": "3600",
			},
		},
		Spec: networkingv1.IngressSpec{
			IngressClassName: &ingressClassName,
			Rules:            rules,
		},
	}
}

// =============================================================================
// HANDLE DELETION - Clean up when workspace is deleted
// =============================================================================

func (r *WorkspaceReconciler) handleDeletion(ctx context.Context, workspace *devopseev1alpha1.Workspace) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// Update status
	workspace.Status.Phase = devopseev1alpha1.WorkspacePhaseTerminating
	workspace.Status.Message = "Workspace is being deleted"
	r.Status().Update(ctx, workspace)

	// Note: Child resources (Pod, Service, Ingress) are automatically deleted
	// because we set OwnerReferences. Kubernetes garbage collection handles this.

	// Remove finalizer to allow deletion to complete
	logger.Info("Removing finalizer")
	controllerutil.RemoveFinalizer(workspace, FinalizerName)
	if err := r.Update(ctx, workspace); err != nil {
		return ctrl.Result{}, err
	}

	logger.Info("Workspace deletion complete")
	return ctrl.Result{}, nil
}

// =============================================================================
// UPDATE STATUS - Update workspace status
// =============================================================================

func (r *WorkspaceReconciler) updateStatus(ctx context.Context, workspace *devopseev1alpha1.Workspace, phase devopseev1alpha1.WorkspacePhase, message string) error {
	workspace.Status.Phase = phase
	workspace.Status.Message = message
	now := metav1.NewTime(time.Now())
	workspace.Status.LastUpdated = &now
	return r.Status().Update(ctx, workspace)
}

func (r *WorkspaceReconciler) updateStatusFromPod(ctx context.Context, workspace *devopseev1alpha1.Workspace, pod *corev1.Pod) {
	logger := log.FromContext(ctx)
	now := metav1.NewTime(time.Now())

	workspace.Status.PodName = pod.Name
	workspace.Status.PodIP = pod.Status.PodIP
	workspace.Status.LastUpdated = &now

	switch pod.Status.Phase {
	case corev1.PodPending:
		workspace.Status.Phase = devopseev1alpha1.WorkspacePhaseStarting
		workspace.Status.Message = "Pod is starting"
	case corev1.PodRunning:
		workspace.Status.Phase = devopseev1alpha1.WorkspacePhaseRunning
		workspace.Status.Message = "Workspace is ready"
		
		// Set main URL (defaults to port 3000)
		workspace.Status.URL = fmt.Sprintf("http://ws-%s.%s", workspace.Name, IngressDomain)
		
		// Set preview URLs for all exposed ports
		workspace.Status.PreviewURLs = make([]devopseev1alpha1.PreviewURL, 0, len(ExposedPorts))
		for _, port := range ExposedPorts {
			workspace.Status.PreviewURLs = append(workspace.Status.PreviewURLs, devopseev1alpha1.PreviewURL{
				Port: port,
				URL:  fmt.Sprintf("http://%d-ws-%s.%s", port, workspace.Name, IngressDomain),
			})
		}
		
		if workspace.Status.StartedAt == nil {
			workspace.Status.StartedAt = &now
		}
	case corev1.PodFailed:
		workspace.Status.Phase = devopseev1alpha1.WorkspacePhaseFailed
		workspace.Status.Message = "Pod failed"
	case corev1.PodSucceeded:
		workspace.Status.Phase = devopseev1alpha1.WorkspacePhaseStopped
		workspace.Status.Message = "Pod completed"
	}

	if err := r.Status().Update(ctx, workspace); err != nil {
		logger.Error(err, "Failed to update status")
	}
}

// =============================================================================
// HELPERS
// =============================================================================

func (r *WorkspaceReconciler) getLabels(workspace *devopseev1alpha1.Workspace) map[string]string {
	return map[string]string{
		"app":                          "workspace",
		"workspace-id":                 workspace.Name,
		"devopsee.io/workspace":        workspace.Name,
		"devopsee.io/template":         workspace.Spec.Template,
		"app.kubernetes.io/name":       "workspace",
		"app.kubernetes.io/instance":   workspace.Name,
		"app.kubernetes.io/managed-by": "workspace-operator",
	}
}

// =============================================================================
// SETUP WITH MANAGER - Register controller with the manager
// =============================================================================

// SetupWithManager sets up the controller with the Manager.
// This tells controller-runtime to watch Workspace resources and call Reconcile
func (r *WorkspaceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		// Watch Workspace resources
		For(&devopseev1alpha1.Workspace{}).
		// Also watch Pods owned by Workspace (for status updates)
		Owns(&corev1.Pod{}).
		// Also watch Services owned by Workspace
		Owns(&corev1.Service{}).
		// Also watch Ingresses owned by Workspace
		Owns(&networkingv1.Ingress{}).
		Complete(r)
}
