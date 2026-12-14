//go:generate opencontrolplane-gen
package controller

import (
	"context"
	"fmt"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/source"

	"github.com/openmcp-project/controller-utils/pkg/clusters"
	"github.com/openmcp-project/extensibility-utils/pkg/discovery"

	// opencontrolplane-gen:replace github.com/openmcp-project/service-provider-template=MODULE
	apiv1alpha1 "github.com/openmcp-project/service-provider-template/api/v1alpha1"
)

// FinalizerDiscovery holds the ProviderConfig until its Discovery objects have been cleaned up.
var FinalizerDiscovery = apiv1alpha1.GroupVersion.Group + "/discovery"

// ProviderConfigReconciler maintains the Discovery objects of the ProviderConfig.
type ProviderConfigReconciler struct {
	PlatformCluster   *clusters.Cluster
	ProviderName      string
	ProviderNamespace string
}

// Reconcile creates, updates and deletes the Discovery objects of the ProviderConfig.
func (r *ProviderConfigReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	pc := &apiv1alpha1.ProviderConfig{}
	if err := r.PlatformCluster.Client().Get(ctx, req.NamespacedName, pc); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, fmt.Errorf("failed to get providerconfig %q: %w", req.Name, err)
	}

	resolver, err := discovery.NewResolver(discovery.Config{
		ServiceProvider:  r.ProviderName,
		Namespace:        r.ProviderNamespace,
		BaseComponent:    pc.BaseComponentName(),
		DiscoveryConfigs: pc.DiscoveryConfigs(),
	}, r.PlatformCluster)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("failed to create resolver: %w", err)
	}

	if !pc.DeletionTimestamp.IsZero() {
		requeue, err := resolver.Delete(ctx)
		if err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to delete discovery objects: %w", err)
		}
		if requeue {
			return ctrl.Result{RequeueAfter: 5 * time.Second}, nil
		}
		if controllerutil.RemoveFinalizer(pc, FinalizerDiscovery) {
			if err := r.PlatformCluster.Client().Update(ctx, pc); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to remove finalizer from providerconfig: %w", err)
			}
		}
		return ctrl.Result{}, nil
	}

	if controllerutil.AddFinalizer(pc, FinalizerDiscovery) {
		if err := r.PlatformCluster.Client().Update(ctx, pc); err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to add finalizer to providerconfig: %w", err)
		}
	}

	requeue, err := resolver.Apply(ctx)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("failed to apply discovery objects: %w", err)
	}
	if requeue {
		return ctrl.Result{RequeueAfter: 5 * time.Second}, nil
	}
	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *ProviderConfigReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		WatchesRawSource(source.Kind(
			r.PlatformCluster.Cluster().GetCache(),
			&apiv1alpha1.ProviderConfig{},
			&handler.TypedEnqueueRequestForObject[*apiv1alpha1.ProviderConfig]{},
			predicate.NewTypedPredicateFuncs(func(pc *apiv1alpha1.ProviderConfig) bool {
				return pc.GetName() == r.ProviderName
			}),
		)).
		Named("providerconfig").
		Complete(r)
}
