package test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/kubevirt/kubevirt-tekton-tasks/test/constants"
	"github.com/kubevirt/kubevirt-tekton-tasks/test/framework"

	"k8s.io/client-go/rest"
)

const registryPort = 5000
const registryImage = "docker.io/library/registry:2"
const registryRepo = "disk-uploader-e2e"
const registryTag = "test"

var registryManifestAccept = strings.Join([]string{
	"application/vnd.docker.distribution.manifest.v2+json",
	"application/vnd.docker.distribution.manifest.list.v2+json",
	"application/vnd.oci.image.manifest.v1+json",
	"application/vnd.oci.image.index.v1+json",
}, ", ")

func deployEphemeralRegistry(f *framework.Framework) (string, error) {
	name := constants.E2ETestsRandomName("registry")
	if err := createRegistryAndWait(f, name); err != nil {
		cleanupEphemeralRegistry(f, name)
		return "", err
	}
	return name, nil
}

func registryImageDestination(namespace, service string) string {
	return fmt.Sprintf("http://%s.%s.svc:%d/%s:%s", service, namespace, registryPort, registryRepo, registryTag)
}

type registryManifest struct {
	Config struct {
		Digest string `json:"digest"`
	} `json:"config"`
}

func registryManifestDigest(f *framework.Framework, namespace, service, repo, tag string) (string, string, error) {
	url := registryProxyURL(f, namespace, service, registryPort, fmt.Sprintf("v2/%s/manifests/%s", repo, tag))
	body, header, err := registryProxyGet(f, url, registryManifestAccept)
	if err != nil {
		return "", "", fmt.Errorf("could not fetch manifest for %s:%s: %w", repo, tag, err)
	}
	digest := header.Get("Docker-Content-Digest")
	if digest == "" {
		sum := sha256.Sum256(body)
		digest = fmt.Sprintf("sha256:%x", sum)
	}
	var manifest registryManifest
	if err := json.Unmarshal(body, &manifest); err != nil {
		return "", "", fmt.Errorf("could not parse manifest for %s:%s: %w", repo, tag, err)
	}
	return digest, manifest.Config.Digest, nil
}

func registryImageConfig(f *framework.Framework, namespace, service, repo, configDigest string) (string, string, error) {
	url := registryProxyURL(f, namespace, service, registryPort, fmt.Sprintf("v2/%s/blobs/%s", repo, configDigest))
	body, _, err := registryProxyGet(f, url, "")
	if err != nil {
		return "", "", fmt.Errorf("could not fetch config blob %s: %w", configDigest, err)
	}
	var config struct {
		Architecture string `json:"architecture"`
		OS           string `json:"os"`
	}
	if err := json.Unmarshal(body, &config); err != nil {
		return "", "", fmt.Errorf("could not parse image config blob %s: %w", configDigest, err)
	}
	return config.Architecture, config.OS, nil
}

func registryProxyURL(f *framework.Framework, namespace, service string, port int, path string) string {
	return fmt.Sprintf("%s/api/v1/namespaces/%s/services/%s:%d/proxy/%s",
		strings.TrimSuffix(f.RestConfig.Host, "/"), namespace, service, port, strings.TrimPrefix(path, "/"))
}

func registryProxyGet(f *framework.Framework, url, accept string) ([]byte, http.Header, error) {
	client, err := proxyHTTPClient(f)
	if err != nil {
		return nil, nil, err
	}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("could not build request for %q: %w", url, err)
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	return doProxyRequest(client, req)
}

func proxyHTTPClient(f *framework.Framework) (*http.Client, error) {
	transport, err := rest.TransportFor(f.RestConfig)
	if err != nil {
		return nil, fmt.Errorf("could not build transport for the apiserver: %w", err)
	}
	return &http.Client{Transport: transport, Timeout: 60 * time.Second}, nil
}

func doProxyRequest(client *http.Client, req *http.Request) ([]byte, http.Header, error) {
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("could not fetch %q: %w", req.URL, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("could not read response body for %q: %w", req.URL, err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, resp.Header, fmt.Errorf("unexpected status %d for %q: %s", resp.StatusCode, req.URL, string(body))
	}
	return body, resp.Header, nil
}
