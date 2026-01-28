// =============================================================================
// Group Version Info - Register types with Kubernetes
// =============================================================================
//
// PURPOSE:
// This file registers our custom types (Workspace, WorkspaceList) with the
// Kubernetes API machinery. This is required so that controller-runtime
// knows how to work with our types.
//
// ANALOGY:
// Like registering your models with an ORM, or registering routes with Express.
//
// EXPRESS.JS EQUIVALENT:
//   // In Express, you register routes:
//   app.use('/api/workspaces', workspaceRouter);
//
//   // In Kubernetes, we register resource types:
//   scheme.AddKnownTypes(GroupVersion, &Workspace{}, &WorkspaceList{})
//
// =============================================================================

package v1alpha1

import (
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/scheme"
)

var (
	// GroupVersion is the group and version for our CRD
	// This matches what we defined in crd.yaml: devopsee.io/v1alpha1
	GroupVersion = schema.GroupVersion{
		Group:   "devopsee.io",
		Version: "v1alpha1",
	}

	// SchemeBuilder is used to add types to the scheme
	SchemeBuilder = &scheme.Builder{GroupVersion: GroupVersion}

	// AddToScheme adds the types in this group-version to the given scheme
	AddToScheme = SchemeBuilder.AddToScheme
)

func init() {
	// Register our types with the SchemeBuilder
	// This is called automatically when the package is imported
	SchemeBuilder.Register(&Workspace{}, &WorkspaceList{})
}
