package hash

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
)

// Sum calcule un condensat SHA-256 hexadécimal du secret combiné au sel.
// Ce package étant sous auth/internal/hash, seul le sous-arbre auth/ peut l'importer.
// (Note pédagogique : en production, utilisez argon2id ou bcrypt pour des mots de passe.)
func Sum(salt, secret string) string {
	h := sha256.New()
	_, _ = h.Write([]byte(salt))
	_, _ = h.Write([]byte{':'})
	_, _ = h.Write([]byte(secret))
	return hex.EncodeToString(h.Sum(nil))
}

// Equal compare deux condensats en temps constant pour éviter les attaques temporelles.
func Equal(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
