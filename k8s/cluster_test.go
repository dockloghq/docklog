package k8s

import (
	"bufio"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"docklog/config"

	appsv1 "k8s.io/api/apps/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/client-go/rest"
)

func ptr[T any](v T) *T { return &v }

func meta(name string) metav1.ObjectMeta {
	return metav1.ObjectMeta{Name: name, Namespace: "shop", UID: "uid-1"}
}

// shop is a small cluster: one web deployment with everything that can hang off it.
func shop() *fake.Clientset {
	pod := &corev1.Pod{ObjectMeta: meta("web-abc-1")}
	pod.Labels = map[string]string{"app": "web", "tier": "front"}
	pod.OwnerReferences = []metav1.OwnerReference{{Kind: "ReplicaSet", Name: "web-abc", Controller: ptr(true)}}
	limits := corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("500m"), corev1.ResourceMemory: resource.MustParse("128Mi")}
	pod.Spec = corev1.PodSpec{
		NodeName:       "node-1",
		InitContainers: []corev1.Container{{Name: "migrate", Image: "web:1"}},
		Containers: []corev1.Container{
			{
				Name: "web", Image: "web:1",
				Resources: corev1.ResourceRequirements{Limits: limits},
				Ports:     []corev1.ContainerPort{{ContainerPort: 8080, Protocol: corev1.ProtocolTCP}},
				Env: []corev1.EnvVar{
					{Name: "MODE", Value: "prod"},
					{Name: "TOKEN", ValueFrom: &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
						LocalObjectReference: corev1.LocalObjectReference{Name: "web-secret"}, Key: "token"}}},
				},
				EnvFrom: []corev1.EnvFromSource{{ConfigMapRef: &corev1.ConfigMapEnvSource{LocalObjectReference: corev1.LocalObjectReference{Name: "web-env"}}}},
			},
			{Name: "proxy", Image: "proxy:2"},
		},
		Volumes: []corev1.Volume{
			{Name: "conf", VolumeSource: corev1.VolumeSource{ConfigMap: &corev1.ConfigMapVolumeSource{LocalObjectReference: corev1.LocalObjectReference{Name: "web-conf"}}}},
			{Name: "gone", VolumeSource: corev1.VolumeSource{Secret: &corev1.SecretVolumeSource{SecretName: "not-there"}}},
		},
	}
	pod.Status = corev1.PodStatus{
		Phase: corev1.PodRunning,
		ContainerStatuses: []corev1.ContainerStatus{
			{Name: "web", Image: "web:1", Ready: true, RestartCount: 2, State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}},
			{Name: "proxy", Image: "proxy:2", RestartCount: 1, State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"}}},
		},
	}
	done := &corev1.Pod{ObjectMeta: meta("backup"), Status: corev1.PodStatus{Phase: corev1.PodSucceeded}}

	rs := &appsv1.ReplicaSet{ObjectMeta: meta("web-abc")}
	rs.OwnerReferences = []metav1.OwnerReference{{Kind: "Deployment", Name: "web"}}
	deployment := &appsv1.Deployment{ObjectMeta: meta("web"),
		Spec:   appsv1.DeploymentSpec{Replicas: ptr(int32(3)), Template: corev1.PodTemplateSpec{Spec: pod.Spec}},
		Status: appsv1.DeploymentStatus{ReadyReplicas: 3, Conditions: []appsv1.DeploymentCondition{{Type: appsv1.DeploymentAvailable, Status: corev1.ConditionTrue}}}}
	hurt := &appsv1.Deployment{ObjectMeta: meta("api"), Status: appsv1.DeploymentStatus{UnavailableReplicas: 1,
		Conditions: []appsv1.DeploymentCondition{{Type: appsv1.DeploymentAvailable, Status: corev1.ConditionTrue}}}}
	hpa := &autoscalingv2.HorizontalPodAutoscaler{ObjectMeta: meta("web-scaler"), Spec: autoscalingv2.HorizontalPodAutoscalerSpec{
		ScaleTargetRef: autoscalingv2.CrossVersionObjectReference{Kind: "Deployment", Name: "web"}, MaxReplicas: 9,
		Metrics: []autoscalingv2.MetricSpec{{Type: autoscalingv2.ResourceMetricSourceType, Resource: &autoscalingv2.ResourceMetricSource{
			Name: corev1.ResourceCPU, Target: autoscalingv2.MetricTarget{AverageUtilization: ptr(int32(70))}}}}}}
	svc := &corev1.Service{ObjectMeta: meta("web"), Spec: corev1.ServiceSpec{Type: corev1.ServiceTypeNodePort,
		Selector: map[string]string{"tier": "front", "app": "web"},
		Ports:    []corev1.ServicePort{{Port: 80, Protocol: corev1.ProtocolTCP, NodePort: 30080}}}}
	other := &corev1.Service{ObjectMeta: meta("db"), Spec: corev1.ServiceSpec{Selector: map[string]string{"app": "db"}}}
	headless := &corev1.Service{ObjectMeta: meta("external")}

	event := func(name, kind, about string, at int64) *corev1.Event {
		return &corev1.Event{ObjectMeta: meta(name), Type: kind, LastTimestamp: metav1.Unix(at, 0),
			InvolvedObject: corev1.ObjectReference{Kind: "Pod", Name: about}}
	}
	return fake.NewClientset(pod, done, rs, deployment, hurt, hpa, svc, other, headless,
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "shop"}}, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "default"}},
		&corev1.ConfigMap{ObjectMeta: meta("web-env"), Data: map[string]string{"A": "1"}},
		&corev1.ConfigMap{ObjectMeta: meta("web-conf")},
		&corev1.Secret{ObjectMeta: meta("web-secret"), Type: corev1.SecretTypeOpaque, Data: map[string][]byte{"token": []byte("hunter2"), "cert": []byte("x")}},
		event("old", "Warning", "web-abc-1", 100), event("new", "Normal", "web-abc-1", 200), event("other", "Warning", "backup", 150))
}

func onlyNamespaces(t *testing.T, names ...string) {
	before := config.K8sNamespaces
	config.K8sNamespaces = names
	t.Cleanup(func() { config.K8sNamespaces = before })
}

func TestListPods(t *testing.T) {
	pods, err := ListPods(context.Background(), shop(), " shop ")
	if err != nil || len(pods) != 2 {
		t.Fatalf("pods = %+v, err = %v", pods, err)
	}
	web := pods[1]
	if web.Name != "web-abc-1" || web.Ready != "1/2" || web.Restarts != 3 || web.Status != "CrashLoopBackOff" {
		t.Errorf("web pod = %+v", web)
	}
	if !reflect.DeepEqual(web.Images, []string{"web:1", "proxy:2"}) {
		t.Errorf("images = %v", web.Images)
	}
}

func TestPodDetail(t *testing.T) {
	d, err := GetPodDetail(context.Background(), shop(), "shop", "web-abc-1")
	if err != nil {
		t.Fatal(err)
	}
	for what, got := range map[string][2][]string{
		"workloads": {d.LinkedWorkloads, {"Deployment/web"}},
		"services":  {d.LinkedServices, {"web"}},
		"scalers":   {d.LinkedHPAs, {"web-scaler"}},
		"env":       {d.Containers[0].Env, {"MODE=prod", "TOKEN=<secret:web-secret/token>"}},
		"volumes":   {d.Volumes, {"conf: ConfigMap(web-conf)", "gone: Secret(not-there)"}},
	} {
		if !reflect.DeepEqual(got[0], got[1]) {
			t.Errorf("%s = %v, want %v", what, got[0], got[1])
		}
	}
	if len(d.ConfigMaps) != 2 || len(d.InitContainers) != 1 || d.Containers[0].MemoryLimit != "128Mi" {
		t.Errorf("detail = %+v", d)
	}
	if len(d.Secrets) != 1 || !reflect.DeepEqual(d.Secrets[0].Keys, []string{"cert", "token"}) {
		t.Errorf("secrets = %+v", d.Secrets)
	}
	if strings.Contains(fmt.Sprintf("%+v", d), "hunter2") {
		t.Error("the value of a secret is in the answer")
	}
	if _, err := GetPodDetail(context.Background(), shop(), "shop", "nope"); err == nil {
		t.Error("an unknown pod gave no error")
	}
}

func TestWorkloads(t *testing.T) {
	ctx, client := context.Background(), shop()
	deployments, err := ListDeployments(ctx, client, "shop")
	if err != nil || len(deployments) != 2 {
		t.Fatalf("deployments = %+v, err = %v", deployments, err)
	}
	if d := deployments[0]; d.Name != "api" || d.Status != "Degraded" || d.Replicas != 1 {
		t.Errorf("api = %+v", d)
	}
	if d := deployments[1]; d.Status != "Available" || d.Replicas != 3 {
		t.Errorf("web = %+v", d)
	}
	hpas, err := ListHPAs(ctx, client, "shop")
	if err != nil || len(hpas) != 1 || hpas[0].Metrics != "cpu 70%" || hpas[0].MinReplicas != 1 || hpas[0].TargetName != "web" {
		t.Errorf("hpas = %+v, err = %v", hpas, err)
	}
	services, err := ListServices(ctx, client, "shop")
	if err != nil || len(services) != 3 || services[2].Ports != "80/TCP:30080" || services[2].Selector != "app=web, tier=front" {
		t.Errorf("services = %+v, err = %v", services, err)
	}
	events, err := ListEvents(ctx, client, "shop")
	if err != nil || len(events) != 3 || events[0].Name != "new" || events[2].Name != "old" {
		t.Errorf("events = %+v, err = %v", events, err)
	}
}

func TestOverviewCountsOnlyWhatTheUserMayOpen(t *testing.T) {
	all, err := GetOverview(context.Background(), shop(), "shop", nil)
	if err != nil || all.Pods != 2 || all.RunningPods != 1 || all.Deployments != 2 || all.Services != 3 || all.HPAs != 1 || all.WarningEvents != 2 {
		t.Errorf("all = %+v, err = %v", all, err)
	}
	web, err := GetOverview(context.Background(), shop(), "shop", func(names ...string) bool {
		for _, name := range names {
			if strings.HasPrefix(name, "web") {
				return true
			}
		}
		return false
	})
	if err != nil || web.Pods != 1 || web.Deployments != 1 || web.Services != 1 || web.HPAs != 1 || web.WarningEvents != 1 {
		t.Errorf("web = %+v, err = %v", web, err)
	}
}

func TestNamespaceLimit(t *testing.T) {
	ctx, client := context.Background(), shop()
	found, err := ListNamespaces(ctx, client)
	if err != nil || len(found) != 2 || found[0].Name != "default" {
		t.Errorf("namespaces = %+v, err = %v", found, err)
	}
	onlyNamespaces(t, "default")
	if found, _ := ListNamespaces(ctx, client); len(found) != 1 {
		t.Errorf("limited namespaces = %+v", found)
	}
	for name, call := range map[string]func() error{
		"pods":        func() error { _, err := ListPods(ctx, client, "shop"); return err },
		"detail":      func() error { _, err := GetPodDetail(ctx, client, "shop", "web-abc-1"); return err },
		"logs":        func() error { _, err := ReadPodLogs(ctx, client, "shop", "web-abc-1", PodLogRequest{}); return err },
		"all logs":    func() error { _, err := OpenPodLogs(ctx, client, "shop", "web-abc-1", "", time.Time{}); return err },
		"live logs":   func() error { _, err := StreamPodLogs(ctx, client, "shop", "web-abc-1", "", 1); return err },
		"stats":       func() error { _, err := GetPodStatsNow(ctx, client, "shop", "web-abc-1"); return err },
		"action":      func() error { return ExecutePodAction(ctx, client, "shop", "web-abc-1", "remove") },
		"deployments": func() error { _, err := ListDeployments(ctx, client, "shop"); return err },
		"scalers":     func() error { _, err := ListHPAs(ctx, client, "shop"); return err },
		"services":    func() error { _, err := ListServices(ctx, client, "shop"); return err },
		"events":      func() error { _, err := ListEvents(ctx, client, "shop"); return err },
		"overview":    func() error { _, err := GetOverview(ctx, client, "shop", nil); return err },
	} {
		if err := call(); err == nil || !strings.Contains(err.Error(), "not allowed") {
			t.Errorf("%s of a closed namespace: err = %v", name, err)
		}
	}
}

func TestPodLogs(t *testing.T) {
	ctx, client := context.Background(), shop()
	lines, err := ReadPodLogs(ctx, client, "shop", "web-abc-1", PodLogRequest{})
	if err != nil || len(lines) != 1 {
		t.Errorf("lines = %v, err = %v", lines, err)
	}
	if n, err := CountPodLogs(ctx, client, "shop", "web-abc-1", "proxy"); err != nil || n != 1 {
		t.Errorf("count = %d, err = %v", n, err)
	}
	stream, err := StreamPodLogs(ctx, client, "shop", "web-abc-1", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	if !bufio.NewScanner(stream).Scan() {
		t.Error("the live log is empty")
	}
	if _, err := ReadPodLogs(ctx, client, "shop", "web-abc-1", PodLogRequest{Until: "soon"}); err == nil {
		t.Error("a wrong end time gave no error")
	}
}

func TestFilterLinesUntil(t *testing.T) {
	lines := []string{"2027-01-01T10:00:00Z one", "2027-01-01T10:00:01.5Z two", "no time", "2027-01-01T10:00:02Z three"}
	until, err := parseLogTimestamp("2027-01-01T10:00:01.5Z")
	if err != nil {
		t.Fatal(err)
	}
	if got := filterLinesUntil(lines, until); !reflect.DeepEqual(got, lines[:2]) {
		t.Errorf("lines = %v", got)
	}
	if ts, err := parseLogTimestamp("1700000000"); err != nil || ts.Unix() != 1700000000 {
		t.Errorf("unix time = %v, err = %v", ts, err)
	}
}

func TestDefaultPodContainer(t *testing.T) {
	two := corev1.PodSpec{Containers: []corev1.Container{{Name: "a"}, {Name: "b"}}}
	running := corev1.PodStatus{ContainerStatuses: []corev1.ContainerStatus{{Name: "a"}, {Name: "b", State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}}}}
	for want, pod := range map[string]*corev1.Pod{
		"":  nil,
		"a": {Spec: two},
		"b": {Spec: two, Status: running},
	} {
		if got := DefaultPodContainer(pod); got != want {
			t.Errorf("container = %q, want %q", got, want)
		}
	}
}

func TestServerAddressFromInsideAContainer(t *testing.T) {
	server, rewrite, insecure := config.K8sAPIServer, config.K8sRewriteLocalhost, config.K8sInsecureSkipTLS
	t.Cleanup(func() {
		config.K8sAPIServer, config.K8sRewriteLocalhost, config.K8sInsecureSkipTLS = server, rewrite, insecure
	})
	for _, tc := range []struct {
		host, override, wantHost, wantName string
		rewrite, insecure                  bool
	}{
		{host: "https://127.0.0.1:6443", wantHost: "https://127.0.0.1:6443"},
		{host: "https://127.0.0.1:6443", rewrite: true, wantHost: "https://host.docker.internal:6443", wantName: "localhost"},
		{host: "https://cluster:6443", rewrite: true, wantHost: "https://cluster:6443"},
		{host: "https://127.0.0.1:6443", override: "https://10.0.0.5:6443", wantHost: "https://10.0.0.5:6443"},
		{host: "https://cluster:6443", insecure: true, wantHost: "https://cluster:6443"},
	} {
		config.K8sAPIServer, config.K8sRewriteLocalhost, config.K8sInsecureSkipTLS = tc.override, tc.rewrite, tc.insecure
		cfg := &rest.Config{Host: tc.host}
		applyAPIServerOverrides(cfg)
		if cfg.Host != tc.wantHost || cfg.ServerName != tc.wantName || cfg.Insecure != tc.insecure {
			t.Errorf("%+v gave host %s, name %q, insecure %v", tc, cfg.Host, cfg.ServerName, cfg.Insecure)
		}
	}
}

func TestPodStats(t *testing.T) {
	kube := config.KubeConfig
	t.Cleanup(func() { config.KubeConfig = kube })
	metrics := true
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !metrics {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"kind":"PodMetrics","apiVersion":"metrics.k8s.io/v1beta1","metadata":{"name":"web-abc-1"},
			"containers":[{"name":"web","usage":{"cpu":"100m","memory":"32Mi"}},{"name":"proxy","usage":{"cpu":"25m","memory":"8Mi"}}]}`)
	}))
	defer api.Close()
	config.KubeConfig = filepath.Join(t.TempDir(), "config")
	os.WriteFile(config.KubeConfig, []byte(`{apiVersion: v1, kind: Config, current-context: a, contexts: [{name: a, context: {cluster: a}}], clusters: [{name: a, cluster: {server: "`+api.URL+`"}}]}`), 0o600)

	stats, err := GetPodStatsNow(context.Background(), shop(), "shop", "web-abc-1")
	if err != nil || !stats.MetricsAvailable || stats.CPU != 25 || stats.Memory != 40<<20 || stats.MemoryLimit != 128<<20 {
		t.Errorf("stats = %+v, err = %v", stats, err)
	}
	metrics = false
	stats, err = GetPodStatsNow(context.Background(), shop(), "shop", "web-abc-1")
	if err != nil || stats.MetricsAvailable || stats.CPULimitMilli != 500 {
		t.Errorf("without metrics-server: stats = %+v, err = %v", stats, err)
	}
}
