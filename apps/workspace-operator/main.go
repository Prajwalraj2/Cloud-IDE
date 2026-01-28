// =============================================================================
// DevOpsee Workspace Operator - Main Entry Point
// =============================================================================
//
// PURPOSE:
// This is the entry point for the workspace operator. It sets up the
// controller-runtime manager and starts the controller.
//
// HOW IT WORKS:
// 1. Create a Manager (handles leader election, health checks, etc.)
// 2. Register our Workspace types with the scheme
// 3. Create and register our WorkspaceReconciler
// 4. Start the manager (runs forever, watching for events)
//
// EXPRESS.JS EQUIVALENT:
//   const app = express();
//   app.use(workspaceRoutes);
//   app.listen(PORT, () => console.log('Server started'));
//
// RUN LOCALLY:
//   go run main.go
//
// =============================================================================

package main

import (
	"flag"
	"os"

	// Import Kubernetes API types
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	// Import our custom types and controller
	devopseev1alpha1 "github.com/devopsee/workspace-operator/api/v1alpha1"
	"github.com/devopsee/workspace-operator/controllers"
)

// =============================================================================
// SCHEME SETUP
// =============================================================================

var (
	// scheme is used to add all the types we need to the client
	scheme = runtime.NewScheme()

	// setupLog is the logger for setup
	setupLog = ctrl.Log.WithName("setup")
)

func init() {
	// Add Kubernetes core types (Pod, Service, Ingress, etc.)
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))

	// Add our custom types (Workspace)
	utilruntime.Must(devopseev1alpha1.AddToScheme(scheme))
}

// =============================================================================
// MAIN
// =============================================================================

func main() {
	// -------------------------------------------------------------------------
	// PARSE FLAGS
	// -------------------------------------------------------------------------
	var metricsAddr string
	var probeAddr string
	var enableLeaderElection bool

	flag.StringVar(&metricsAddr, "metrics-bind-address", ":8080", "The address the metric endpoint binds to.")
	flag.StringVar(&probeAddr, "health-probe-bind-address", ":8081", "The address the probe endpoint binds to.")
	flag.BoolVar(&enableLeaderElection, "leader-elect", false, "Enable leader election for controller manager.")
	flag.Parse()

	// -------------------------------------------------------------------------
	// SETUP LOGGING
	// -------------------------------------------------------------------------
	opts := zap.Options{
		Development: true,
	}
	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))

	setupLog.Info("Starting DevOpsee Workspace Operator")

	// -------------------------------------------------------------------------
	// CREATE MANAGER
	// -------------------------------------------------------------------------
	// The Manager is the top-level controller-runtime component
	// It handles:
	// - Kubernetes client creation
	// - Cache management
	// - Leader election (for HA)
	// - Health/ready endpoints
	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme: scheme,
		Metrics: metricsserver.Options{
			BindAddress: metricsAddr,
		},
		HealthProbeBindAddress: probeAddr,
		LeaderElection:         enableLeaderElection,
		LeaderElectionID:       "workspace-operator.devopsee.io",
	})
	if err != nil {
		setupLog.Error(err, "unable to create manager")
		os.Exit(1)
	}

	// -------------------------------------------------------------------------
	// SETUP CONTROLLER
	// -------------------------------------------------------------------------
	// Register our WorkspaceReconciler with the manager
	if err = (&controllers.WorkspaceReconciler{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "Workspace")
		os.Exit(1)
	}

	// -------------------------------------------------------------------------
	// HEALTH CHECKS
	// -------------------------------------------------------------------------
	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up health check")
		os.Exit(1)
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up ready check")
		os.Exit(1)
	}

	// -------------------------------------------------------------------------
	// START MANAGER
	// -------------------------------------------------------------------------
	setupLog.Info("Starting manager")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "problem running manager")
		os.Exit(1)
	}
}
