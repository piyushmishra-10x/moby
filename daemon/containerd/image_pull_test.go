package containerd

import (
	"testing"

	"github.com/moby/buildkit/util/attestation"
	policyimage "github.com/moby/policy-helpers/image"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"gotest.tools/v3/assert"
)

type staticFeatures map[string]bool

func (f staticFeatures) Features() map[string]bool { return f }

func TestLazyPull(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		snapshotter string
		features    featuresProvider
		expected    bool
	}{
		{name: "remote snapshotter without features", snapshotter: "stargz", expected: true},
		{name: "regular snapshotter without features", snapshotter: "overlayfs", expected: false},
		{name: "unset feature uses snapshotter default", snapshotter: "stargz", features: staticFeatures{}, expected: true},
		{name: "feature disables remote snapshotter", snapshotter: "stargz", features: staticFeatures{"lazy-pull": false}, expected: false},
		{name: "feature enables regular snapshotter", snapshotter: "overlayfs", features: staticFeatures{"lazy-pull": true}, expected: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			i := &ImageService{features: tc.features}
			assert.Equal(t, i.lazyPull(tc.snapshotter), tc.expected)
		})
	}
}

func TestIsReferrer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		desc     ocispec.Descriptor
		expected bool
	}{
		{name: "image manifest", desc: ocispec.Descriptor{MediaType: ocispec.MediaTypeImageManifest}, expected: false},
		{
			name: "attestation manifest",
			desc: ocispec.Descriptor{
				MediaType:   ocispec.MediaTypeImageManifest,
				Annotations: map[string]string{attestation.DockerAnnotationReferenceType: attestation.DockerAnnotationReferenceTypeDefault},
			},
			expected: true,
		},
		{name: "cosign signature", desc: ocispec.Descriptor{MediaType: ocispec.MediaTypeImageManifest, ArtifactType: policyimage.ArtifactTypeCosignSignature}, expected: true},
		{name: "sigstore bundle", desc: ocispec.Descriptor{MediaType: ocispec.MediaTypeImageManifest, ArtifactType: policyimage.ArtifactTypeSigstoreBundle}, expected: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, isReferrer(tc.desc), tc.expected)
		})
	}
}
