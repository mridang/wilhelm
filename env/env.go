package env

import (
	"context"
	"errors"
	"fmt"

	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

var (
	errNilConfig      = errors.New("nil *rest.Config")
	errEmptyNamespace = errors.New("empty namespace")
)

// DefaultNamespace is the namespace that a test uses when it does not name one.
const DefaultNamespace = "default"

// Env is the per-test environment passed to wilhelm's resource getters and
// AssertPartial dispatcher. It owns a Kubernetes typed client, a dynamic
// client (for CRDs that wilhelm does not have a typed clientset for), the
// target namespace, and a base context used by every API call.
type Env struct {
	// Ctx is forwarded to every API call. Tests may set a per-test timeout
	// or cancellation context by replacing this field.
	Ctx context.Context

	// Namespace is the target namespace for every namespaced lookup.
	Namespace string

	// Client is the typed Kubernetes clientset.
	Client kubernetes.Interface

	// DynamicClient fetches arbitrary resources (CRDs and core types alike)
	// as unstructured.Unstructured values.
	DynamicClient *dynamic.DynamicClient
}

// NewEnvWithContext builds an Env from a *rest.Config, a base context and a
// target namespace. Tests obtain the rest.Config however they like
// (in-cluster, kubeconfig file, custom transport) and pass it in.
//
//nolint:revive // the context is deliberately the second parameter.
func NewEnvWithContext(cfg *rest.Config, ctx context.Context, namespace string) (*Env, error) {
	if cfg == nil {
		return nil, errNilConfig
	}
	if namespace == "" {
		return nil, errEmptyNamespace
	}
	client, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("kubernetes.NewForConfig: %w", err)
	}
	dyn, err := dynamic.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("dynamic.NewForConfig: %w", err)
	}
	return &Env{
		Ctx:           ctx,
		Namespace:     namespace,
		Client:        client,
		DynamicClient: dyn,
	}, nil
}

// WithNamespace returns a copy of env that targets namespace. The copy shares
// the clients and the base context with env.
func (env *Env) WithNamespace(namespace string) *Env {
	next := *env
	next.Namespace = namespace
	return &next
}
