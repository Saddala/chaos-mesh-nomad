/*
Copyright 2023.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package nomadchaos

import (
	"context"
	"time"

	"github.com/hashicorp/nomad/api"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	"github.com/chaos-mesh/chaos-mesh/api/v1alpha1"
	"github.com/chaos-mesh/chaos-mesh/pkg/nomad"
)

// NomadChaosReconciler reconciles a NomadChaos object
type NomadChaosReconciler struct {
	client.Client
	Scheme      *runtime.Scheme
	NomadClient *nomad.Client
}

//+kubebuilder:rbac:groups=chaos-mesh.org,resources=nomadchaos,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=chaos-mesh.org,resources=nomadchaos/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=chaos-mesh.org,resources=nomadchaos/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the NomadChaos object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.11.0/pkg/reconcile
func (r *NomadChaosReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	var nomadChaos v1alpha1.NomadChaos
	if err := r.Get(ctx, req.NamespacedName, &nomadChaos); err != nil {
		logger.Error(err, "unable to fetch NomadChaos")
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if nomadChaos.Spec.NodeChaos != nil {
		return r.reconcileNodeChaos(ctx, &nomadChaos)
	}

	if nomadChaos.Spec.JobChaos != nil {
		return r.reconcileJobChaos(ctx, &nomadChaos)
	}

	if nomadChaos.Spec.AllocChaos != nil {
		return r.reconcileAllocChaos(ctx, &nomadChaos)
	}

	logger.Info("No chaos type specified")
	return ctrl.Result{}, nil
}

func (r *NomadChaosReconciler) reconcileNodeChaos(ctx context.Context, nomadChaos *v1alpha1.NomadChaos) (ctrl.Result, error) {
	logger := log.FromContext(ctx)
	spec := nomadChaos.Spec.NodeChaos

	nodes, err := r.NomadClient.GetNodes(spec.Filter)
	if err != nil {
		logger.Error(err, "unable to get nodes from Nomad")
		return ctrl.Result{}, err
	}

	for _, node := range nodes {
		switch spec.Action {
		case "drain":
			logger.Info("draining node", "node", node.Name)
			enable := true
			drainSpec := api.NodeDrainUpdate{
				DrainSpec: &api.DrainSpec{
					Deadline:             10 * time.Second,
					IgnoreSystemJobs:     true,
					IgnoreSystemJobTypes: []string{},
				},
				MarkEligible:   &enable,
				Meta:           make(map[string]string),
				NodeID:         *node.ID,
				DrainStrategy:  nil,
				UpdateStrategy: nil,
			}
			if _, err := r.NomadClient.DrainNode(node.ID, drainSpec); err != nil {
				logger.Error(err, "unable to drain node", "node", node.Name)
				return ctrl.Result{}, err
			}
			// TODO: handle duration
		default:
			logger.Info("unsupported node chaos action", "action", spec.Action)
		}
	}

	return ctrl.Result{}, nil
}

func (r *NomadChaosReconciler) reconcileJobChaos(ctx context.Context, nomadChaos *v1alpha1.NomadChaos) (ctrl.Result, error) {
	logger := log.FromContext(ctx)
	spec := nomadChaos.Spec.JobChaos

	jobs, err := r.NomadClient.GetJobs(spec.Filter)
	if err != nil {
		logger.Error(err, "unable to get jobs from Nomad")
		return ctrl.Result{}, err
	}

	for _, job := range jobs {
		switch spec.Action {
		case "stop":
			logger.Info("stopping job", "job", job.Name)
			if _, err := r.NomadClient.StopJob(job.ID); err != nil {
				logger.Error(err, "unable to stop job", "job", job.Name)
				return ctrl.Result{}, err
			}
		case "scale":
			if spec.Scale == nil {
				logger.Info("scale parameter not specified for job chaos scale action")
				return ctrl.Result{}, nil
			}
			logger.Info("scaling job", "job", job.Name, "scale", *spec.Scale)
			if _, err := r.NomadClient.UpdateJobScale(job.ID, *spec.Scale); err != nil {
				logger.Error(err, "unable to scale job", "job", job.Name)
				return ctrl.Result{}, err
			}
		default:
			logger.Info("unsupported job chaos action", "action", spec.Action)
		}
	}

	return ctrl.Result{}, nil
}

func (r *NomadChaosReconciler) reconcileAllocChaos(ctx context.Context, nomadChaos *v1alpha1.NomadChaos) (ctrl.Result, error) {
	logger := log.FromContext(ctx)
	spec := nomadChaos.Spec.AllocChaos

	allocs, err := r.NomadClient.GetAllocations(spec.Filter)
	if err != nil {
		logger.Error(err, "unable to get allocations from Nomad")
		return ctrl.Result{}, err
	}

	for _, alloc := range allocs {
		switch spec.Action {
		case "stop":
			logger.Info("stopping allocation", "allocation", alloc.ID)
			if err := r.NomadClient.StopAllocation(alloc.ID); err != nil {
				logger.Error(err, "unable to stop allocation", "allocation", alloc.ID)
				return ctrl.Result{}, err
			}
		default:
			logger.Info("unsupported alloc chaos action", "action", spec.Action)
		}
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *NomadChaosReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&v1alpha1.NomadChaos{}).
		Complete(r)
}
