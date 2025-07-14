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

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// NomadChaosSpec defines the desired state of NomadChaos
type NomadChaosSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// NodeChaosSpec defines the desired state of NodeChaos
	NodeChaos *NodeChaosSpec `json:"nodeChaos,omitempty"`

	// JobChaosSpec defines the desired state of JobChaos
	JobChaos *JobChaosSpec `json:"jobChaos,omitempty"`

	// AllocChaosSpec defines the desired state of AllocChaos
	AllocChaos *AllocChaosSpec `json:"allocChaos,omitempty"`
}

// NodeChaosSpec defines the desired state of NodeChaos
type NodeChaosSpec struct {
	// Filter is a Nomad filter expression to select target nodes.
	Filter string `json:"filter"`

	// Action is the action to perform on the target nodes.
	// Supported actions: drain
	Action string `json:"action"`

	// Duration represents the duration of the chaos experiment.
	Duration string `json:"duration,omitempty"`
}

// JobChaosSpec defines the desired state of JobChaos
type JobChaosSpec struct {
	// Filter is a Nomad filter expression to select target jobs.
	Filter string `json:"filter"`

	// Action is the action to perform on the target jobs.
	// Supported actions: stop, scale
	Action string `json:"action"`

	// Scale is the number of instances to scale the job to.
	// Required when action is "scale".
	Scale *int `json:"scale,omitempty"`

	// Duration represents the duration of the chaos experiment.
	Duration string `json:"duration,omitempty"`
}

// AllocChaosSpec defines the desired state of AllocChaos
type AllocChaosSpec struct {
	// Filter is a Nomad filter expression to select target allocations.
	Filter string `json:"filter"`

	// Action is the action to perform on the target allocations.
	// Supported actions: stop
	Action string `json:"action"`

	// Duration represents the duration of the chaos experiment.
	Duration string `json:"duration,omitempty"`
}

// NomadChaosStatus defines the observed state of NomadChaos
type NomadChaosStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file
}

//+kubebuilder:object:root=true
//+kubebuilder:subresource:status

// NomadChaos is the Schema for the nomadchaos API
type NomadChaos struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   NomadChaosSpec   `json:"spec,omitempty"`
	Status NomadChaosStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// NomadChaosList contains a list of NomadChaos
type NomadChaosList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []NomadChaos `json:"items"`
}

func init() {
	SchemeBuilder.Register(&NomadChaos{}, &NomadChaosList{})
}
