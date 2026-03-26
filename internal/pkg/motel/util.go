package motel

import (
	"os"
	"strings"
)

const (
	k8sComputeNameEnv = "KUBERNETES_NODENAME"
)

func getZone() string {
	k8sComputeHost := getK8sComputeHost()
	k8sComputeHostTokens := strings.Split(k8sComputeHost, "-")
	if len(k8sComputeHostTokens) < 3 {
		return ""
	}
	// ru-central1-a-asdfad54sfadsf-dfaew43dfd -> ru-central1-a
	return strings.Join(k8sComputeHostTokens[:3], "-")
}

func getK8sComputeHost() string {
	// format example: ru-central1-a-asdfad54sfadsf-dfaew43dfd
	return os.Getenv(k8sComputeNameEnv)
}
