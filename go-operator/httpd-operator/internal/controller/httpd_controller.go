package controller

import (
	"context"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	webv1 "github.com/andrews/httpd-operator/api/v1"
	"github.com/aws/smithy-go/ptr"
)

// HttpdReconciler reconciles a Httpd object
type HttpdReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=web.mydomain.com,resources=httpds,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=web.mydomain.com,resources=httpds/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=web.mydomain.com,resources=httpds/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete

func (r *HttpdReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	// Fetch the Httpd instance
	var httpd webv1.Httpd
	if err := r.Get(ctx, req.NamespacedName, &httpd); err != nil {
		if errors.IsNotFound(err) {
			// Httpd resource not found. Could have been deleted after reconcile request.
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// Define a Deployment object
	dep := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      httpd.Name + "-deployment",
			Namespace: httpd.Namespace,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: ptr.Int32(1),
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{"app": httpd.Name},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{"app": httpd.Name},
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{
							Name:  "httpd",
							Image: "httpd:latest",
							Ports: []corev1.ContainerPort{{ContainerPort: 80}},
						},
					},
				},
			},
		},
	}

	// Check if Deployment already exists
	var existing appsv1.Deployment
	err := r.Get(ctx, client.ObjectKey{Name: dep.Name, Namespace: dep.Namespace}, &existing)
	if err != nil && errors.IsNotFound(err) {
		// Create the Deployment
		if err := r.Create(ctx, dep); err != nil {
			log.Error(err, "Failed to create Deployment")
			return ctrl.Result{}, err
		}
		log.Info("Deployment created successfully", "Deployment.Name", dep.Name)
	} else if err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *HttpdReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&webv1.Httpd{}).
		Complete(r)
}

// Helper function to get pointer for int32
// func ptr.Int32(i int32) *int32 {
// 	return &i
// }
