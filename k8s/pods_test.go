package k8s

import (
	"context"
	"errors"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func testPod(managed bool) *corev1.Pod {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "api", Namespace: "default", UID: "u1"},
		Status:     corev1.PodStatus{Phase: corev1.PodRunning},
	}
	if managed {
		yes := true
		pod.OwnerReferences = []metav1.OwnerReference{{Kind: "ReplicaSet", Name: "api", Controller: &yes}}
	}
	return pod
}

func TestExecutePodAction(t *testing.T) {
	cases := []struct {
		action  string
		managed bool
		want    error
		deleted bool
	}{
		{"restart", true, nil, true},
		{"restart", false, ErrPodUnmanaged, false},
		{"stop", false, ErrPodUnmanaged, false},
		{"remove", false, nil, true},
		{"start", true, ErrPodRunning, false},
	}
	for _, tc := range cases {
		client := fake.NewClientset(testPod(tc.managed))
		err := ExecutePodAction(context.Background(), client, "default", "api", tc.action)
		if !errors.Is(err, tc.want) {
			t.Errorf("%s managed=%v: got %v, want %v", tc.action, tc.managed, err, tc.want)
		}
		pods, _ := client.CoreV1().Pods("default").List(context.Background(), metav1.ListOptions{})
		if deleted := len(pods.Items) == 0; deleted != tc.deleted {
			t.Errorf("%s managed=%v: deleted=%v", tc.action, tc.managed, deleted)
		}
	}
}

func TestRecentOOMKills(t *testing.T) {
	now := time.Now()
	pod := testPod(true)
	ended := func(at time.Time) corev1.ContainerState {
		return corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{Reason: "OOMKilled", FinishedAt: metav1.NewTime(at)}}
	}
	pod.Status.ContainerStatuses = []corev1.ContainerStatus{
		{Name: "app", LastTerminationState: ended(now.Add(-time.Minute))},
		{Name: "old", LastTerminationState: ended(now.Add(-time.Hour))},
	}
	kills, err := RecentOOMKills(context.Background(), fake.NewClientset(pod), "default", now.Add(-5*time.Minute))
	if err != nil || len(kills) != 1 || kills[0].InvolvedName != "api" || kills[0].UID != "u1/app" {
		t.Fatalf("got %+v, %v", kills, err)
	}
}
