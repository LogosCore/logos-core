package builds

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// A build's files and its artifact go through core (docs: minion-build,
// Files): a factory.build carries links to core's own endpoints
// (transfer.go), paths on core's address that the factory follows from
// wherever it reaches core. Each link is signed for one build's file or its
// artifact, until a minute past the build's deadline; the storage behind
// them is never reached by a factory.

// linkPrefix is where the links lead, and the routes that serve them.
const linkPrefix = "/api/factory/builds/"

// FilePath is the path of build's file id: GET.
func FilePath(build, file uuid.UUID) string {
	return linkPrefix + build.String() + "/files/" + file.String()
}

// InputPath is the path of build's input artifact sourceBuild: GET.
func InputPath(build, sourceBuild uuid.UUID) string {
	return linkPrefix + build.String() + "/inputs/" + sourceBuild.String()
}

// ArtifactPath is the path build's artifact is uploaded to: PUT.
func ArtifactPath(build uuid.UUID) string {
	return linkPrefix + build.String() + "/artifact"
}

// SidecarsUploadPath is the path build's sidecars are uploaded to: PUT with
// Logos-Sidecar-Key.
func SidecarsUploadPath(build uuid.UUID) string {
	return linkPrefix + build.String() + "/sidecars"
}

// SidecarPath is the path of one sidecar of build: GET.
func SidecarPath(build uuid.UUID, key string) string {
	return linkPrefix + build.String() + "/sidecars/" + key
}

// LinkSigner signs a transfer path until expires (satisfied by *Links and the
// per-package Links interfaces).
type LinkSigner interface {
	Sign(path string, expires time.Time) string
}

// SignSidecars converts stored BuildSidecars into a protocol map with signed
// download URLs valid until expires. Returns nil when sidecars is empty or
// links is nil.
func SignSidecars(links LinkSigner, build uuid.UUID, sidecars []models.BuildSidecar, expires time.Time) map[string]protocol.BuildSidecar {
	if len(sidecars) == 0 || links == nil {
		return nil
	}
	out := make(map[string]protocol.BuildSidecar, len(sidecars))
	for _, sc := range sidecars {
		out[sc.Key] = protocol.BuildSidecar{
			Filename:  sc.Filename,
			Size:      sc.Size,
			SHA256:    sc.SHA256,
			MediaType: sc.MediaType,
			URL:       links.Sign(SidecarPath(build, sc.Key), expires),
		}
	}
	return out
}

// Link errors: a link that is not core's (or was changed), and one past its
// expiry.
var (
	ErrLinkSignature = errors.New("the link is not signed for this")
	ErrLinkExpired   = errors.New("the link has expired")
)

// Links signs the links a factory.build carries, and checks them when a
// factory follows one. The key is derived from a secret core keeps across
// restarts (JWT_SECRET_KEY), so a build's links outlive a restart of core.
type Links struct {
	key []byte
}

// NewLinks derives the links' key from secret.
func NewLinks(secret string) (*Links, error) {
	if secret == "" {
		return nil, errors.New("builds: the links need a secret")
	}
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte("logos-core build links v1"))
	return &Links{key: m.Sum(nil)}, nil
}

// Sign is path signed until expires: path?expires=<unix seconds>&sig=<hex>.
func (l *Links) Sign(path string, expires time.Time) string {
	exp := strconv.FormatInt(expires.Unix(), 10)
	return path + "?expires=" + exp + "&sig=" + l.mac(path, exp)
}

// Check says whether expires and sig, a link's query, sign path, and the
// link is still good at now.
func (l *Links) Check(path, expires, sig string, now time.Time) error {
	if !hmac.Equal([]byte(sig), []byte(l.mac(path, expires))) {
		return ErrLinkSignature
	}
	exp, err := strconv.ParseInt(expires, 10, 64)
	if err != nil {
		return ErrLinkSignature // never signed so
	}
	if now.Unix() > exp {
		return ErrLinkExpired
	}
	return nil
}

func (l *Links) mac(path, expires string) string {
	m := hmac.New(sha256.New, l.key)
	m.Write([]byte(path))
	m.Write([]byte{0})
	m.Write([]byte(expires))
	return hex.EncodeToString(m.Sum(nil))
}
