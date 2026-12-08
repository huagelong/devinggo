// Package liveplugin implements the signed DevingGo online module format.
package liveplugin

import (
	"archive/zip"
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"unicode/utf8"
)

const PageABI = 2

const MaxPackage = 6 << 20

const ManifestFilename = "plugin.json"

var files = []string{ManifestFilename, "backend.wasm", "index.html"}
var limits = map[string]int64{
	ManifestFilename: 4096,
	"backend.wasm":   12 << 20,
	"index.html":     512 << 10,
	"signature":      ed25519.SignatureSize,
}
var ValidID = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)

type Manifest struct {
	ABI         int    `json:"abi"`
	PageABI     int    `json:"pageAbi"`
	ID          string `json:"id"`
	Title       string `json:"title"`
	Version     int    `json:"version"`
	Description string `json:"description,omitempty"`
}
type Bundle struct {
	Manifest
	Wasm []byte
	HTML string
}

func digest(parts map[string][]byte) []byte {
	h := sha256.New()
	for _, name := range files {
		sum := sha256.Sum256(parts[name])
		h.Write(sum[:])
	}
	return h.Sum(nil)
}
func Pack(manifest, wasm, html []byte, key ed25519.PrivateKey) ([]byte, error) {
	parts := map[string][]byte{ManifestFilename: manifest, "backend.wasm": wasm, "index.html": html}
	parts["signature"] = ed25519.Sign(key, digest(parts))
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	for _, name := range append(append([]string{}, files...), "signature") {
		f, err := w.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err = f.Write(parts[name]); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	_, err := Open(out.Bytes(), key.Public().(ed25519.PublicKey))
	return out.Bytes(), err
}
func Open(data []byte, key ed25519.PublicKey) (Bundle, error) {
	var b Bundle
	if len(data) > MaxPackage || len(key) != ed25519.PublicKeySize {
		return b, errors.New("invalid package size or publisher key")
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return b, err
	}
	if len(z.File) != len(limits) {
		return b, errors.New("unexpected package contents")
	}
	parts := map[string][]byte{}
	for _, f := range z.File {
		limit, ok := limits[f.Name]
		if !ok || parts[f.Name] != nil || f.UncompressedSize64 > uint64(limit) {
			return b, fmt.Errorf("invalid entry %q", f.Name)
		}
		r, err := f.Open()
		if err != nil {
			return b, err
		}
		p, err := io.ReadAll(io.LimitReader(r, limit+1))
		r.Close()
		if err != nil || len(p) == 0 || int64(len(p)) > limit {
			return b, errors.New("invalid package entry")
		}
		parts[f.Name] = p
	}
	if !ed25519.Verify(key, digest(parts), parts["signature"]) {
		return b, errors.New("untrusted module signature")
	}
	if err = json.Unmarshal(parts[ManifestFilename], &b.Manifest); err != nil {
		return b, err
	}
	if b.PageABI != PageABI {
		return b, fmt.Errorf("unsupported page protocol %d: rebuild for pageAbi %d (MessagePort)", b.PageABI, PageABI)
	}
	if b.ABI != 1 || !ValidID.MatchString(b.ID) || b.ID == "system" || b.ID == "api" || b.Version < 1 || b.Title == "" || utf8.RuneCountInString(b.Title) > 50 || utf8.RuneCountInString(b.Description) > 500 {
		return b, errors.New("invalid module manifest")
	}
	b.Wasm = parts["backend.wasm"]
	b.HTML = string(parts["index.html"])
	return b, nil
}
