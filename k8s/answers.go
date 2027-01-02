package k8s

import (
	"context"
	"time"

	"docklog/models"
	"docklog/shared"

	"k8s.io/client-go/kubernetes"
)

const keepAnswers = 4 * time.Second

type answerKey struct {
	client    kubernetes.Interface
	namespace string
}

// The Kubernetes pages ask for these lists every 8 seconds, for every user, and
// the overview needs all of them once more. Callers must not change them.
var (
	podLists        = shared.New[answerKey, []models.K8sPod](keepAnswers)
	deploymentLists = shared.New[answerKey, []models.K8sDeployment](keepAnswers)
	hpaLists        = shared.New[answerKey, []models.K8sHPA](keepAnswers)
	serviceLists    = shared.New[answerKey, []models.K8sService](keepAnswers)
	eventLists      = shared.New[answerKey, []models.K8sEvent](keepAnswers)
)

// Forget drops the shared lists after a change.
func Forget() {
	podLists.Forget()
	deploymentLists.Forget()
	hpaLists.Forget()
	serviceLists.Forget()
	eventLists.Forget()
}

// shareList asks the cluster only when nobody else has just done so.
func shareList[T any](ctx context.Context, lists *shared.Cache[answerKey, []T], client kubernetes.Interface, namespace string, list func(context.Context, kubernetes.Interface, string) ([]T, error)) ([]T, error) {
	return lists.Get(ctx, answerKey{client, namespace}, func(ctx context.Context) ([]T, error) {
		return list(ctx, client, namespace)
	})
}
