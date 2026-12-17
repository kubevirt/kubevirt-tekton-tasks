package image

import (
	"os"
	"path/filepath"

	v1 "github.com/google/go-containerregistry/pkg/v1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Build", func() {
	DescribeTable("sets image platform metadata from architecture", func(architecture, expectedOS string) {
		diskPath := filepath.Join(GinkgoT().TempDir(), "disk.img")
		Expect(os.WriteFile(diskPath, []byte("disk content"), 0o600)).To(Succeed())

		config := v1.Config{Env: []string{"TEST=yes"}}
		containerImage, err := Build(diskPath, config, architecture)
		Expect(err).NotTo(HaveOccurred())

		configFile, err := containerImage.ConfigFile()
		Expect(err).NotTo(HaveOccurred())
		Expect(configFile.Config).To(Equal(config))
		Expect(configFile.Architecture).To(Equal(architecture))
		Expect(configFile.OS).To(Equal(expectedOS))
	},
		Entry("VM architecture is set", "arm64", "linux"),
		Entry("VM architecture is empty", "", ""),
	)
})

var _ = Describe("parseImageReference", func() {
	DescribeTable("parses destinations with the right scheme", func(destination, expectedScheme string, expectError bool) {
		ref, err := parseImageReference(destination)
		if expectError {
			Expect(err).To(HaveOccurred())
			return
		}
		Expect(err).ToNot(HaveOccurred())
		Expect(ref.Context().Scheme()).To(Equal(expectedScheme))
	},
		Entry("plain reference stays https", "quay.io/kubevirtci/tekton-tasks:latest", "https", false),
		Entry("plain reference with explicit port stays https", "registry.example.com:5000/repo:tag", "https", false),
		Entry("https scheme is stripped and stays https", "https://quay.io/kubevirtci/tekton-tasks:latest", "https", false),
		Entry("http scheme is stripped and becomes insecure", "http://localhost:5000/repo:tag", "http", false),
		Entry("http scheme with cluster service DNS", "http://registry.e2e-tests-123.svc:5000/disk-uploader-e2e:test", "http", false),
		Entry("http scheme with empty remainder returns error", "http://", "", true),
		Entry("invalid destination returns error", "INVALID::REF", "", true),
	)
})

