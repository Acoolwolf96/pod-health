package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"


	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

func main() {
	// Load kubeconfig
	var kubeconfig string
	if home := homedir.HomeDir(); home != "" {
		kubeconfig = filepath.Join(home, ".kube", "config")
	} else {
		fmt.Println("Unable to find home directory")
		os.Exit(1)
	}

	// Build the config from the kubeconfig file
	config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading kubeconfig: %v\n", err)
		os.Exit(1)
	}

	// Create a clientset
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating clientset: %v\n", err)
		os.Exit(1)
	}

	// Ask the API for all pods in all namespaces
	pods, err := clientset.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing pods: %v\n", err)
		os.Exit(1)
	}

	// Group pods by namespace
	byNamespace := make(map[string][]corev1.Pod)
	for _, pod := range pods.Items {
		byNamespace[pod.Namespace] = append(byNamespace[pod.Namespace], pod)
	}

	//sort namespaces alphabetically
	namespaces := make([]string, 0, len(byNamespace))
	for ns := range byNamespace {
		namespaces = append(namespaces, ns)
	}
	sort.Strings(namespaces)

	//print pod report
	fmt.Println("Kubernetes Pod Health Report")
	fmt.Println("============================")
	fmt.Println()

	totalPods := 0
	healthyPods := 0

	for _, ns := range namespaces {
		fmt.Printf("Namespace: %s\n", ns)
		for _, pod := range byNamespace[ns] {
			totalPods++
			

			// check if all containers in the pod are ready
			ready := isPodReady(pod)
			status := string(pod.Status.Phase)
			readiness := "Not Ready"

			if ready {
				readiness = "Ready"
				healthyPods++
			}

			fmt.Printf("  - Pod: %s, Status: %s, Readiness: %s\n", pod.Name, status, readiness)
		}
		fmt.Println()
	}
	fmt.Printf("Summary: %d pods total, %d healthy, %d unhealthy\n", totalPods, healthyPods, totalPods-healthyPods)
}

func isPodReady(pod corev1.Pod) bool {
	if pod.Status.Phase != corev1.PodRunning {
		return false
	}
	for _, condition := range pod.Status.Conditions {
		if condition.Type == corev1.PodReady && condition.Status == corev1.ConditionTrue {
			return true
		}
	}
	return false
}