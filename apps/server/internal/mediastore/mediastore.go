package mediastore

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Jiksi/reed/apps/server/internal/store"
)

const CrateScheme = "crate://"

type Manager struct {
	mu         sync.RWMutex
	localDir   string
	crateCfg   store.CrateConnectorConfig
	httpClient *http.Client
	testClient *http.Client
}

type TestResult struct {
	OK               bool     `json:"ok"`
	LatencyMS        int64    `json:"latency_ms"`
	S3Connected      bool     `json:"s3_connected"`
	Buckets          []string `json:"buckets,omitempty"`
	BucketAccessible bool     `json:"bucket_accessible"`
	Message          string   `json:"message"`
	Error            string   `json:"error,omitempty"`
}

func NewManager(localDir string, crateCfg store.CrateConnectorConfig) *Manager {
	return &Manager{
		localDir: strings.TrimSpace(localDir),
		crateCfg: crateCfg.Normalize(),
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
		testClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (m *Manager) UpdateCrateConfig(cfg store.CrateConnectorConfig) {
	if m == nil {
		return
	}
	m.mu.Lock()
	m.crateCfg = cfg.Normalize()
	m.mu.Unlock()
}

func (m *Manager) CrateConfig() store.CrateConnectorConfig {
	if m == nil {
		return store.DefaultCrateConnectorConfig()
	}
	m.mu.RLock()
	cfg := m.crateCfg
	m.mu.RUnlock()
	return cfg
}

func (m *Manager) LocalDir() string {
	if m == nil {
		return ""
	}
	return m.localDir
}

func (m *Manager) ActiveBackend() string {
	cfg := m.CrateConfig()
	if cfg.Enabled && strings.TrimSpace(cfg.BaseURL) != "" && strings.TrimSpace(cfg.Bucket) != "" && strings.TrimSpace(cfg.Token) != "" {
		return "crate"
	}
	return "local"
}

func (m *Manager) AllowsMsgType(msgType string) bool {
	cfg := m.CrateConfig()
	if !cfg.Enabled || len(cfg.MediaTypes) == 0 {
		return true
	}
	mt := strings.ToLower(strings.TrimSpace(msgType))
	for _, allowed := range cfg.MediaTypes {
		if strings.EqualFold(allowed, mt) {
			return true
		}
	}
	return false
}

func ParseRef(ref string) (backend, bucket, key string) {
	trimmed := strings.TrimSpace(ref)
	if strings.HasPrefix(trimmed, CrateScheme) {
		rest := strings.TrimPrefix(trimmed, CrateScheme)
		parts := strings.SplitN(rest, "/", 2)
		if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
			return "crate", parts[0], parts[1]
		}
		return "crate", rest, ""
	}
	return "local", "", trimmed
}

func StorageKind(ref string) string {
	trimmed := strings.TrimSpace(ref)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, CrateScheme) {
		return "crate"
	}
	return "local"
}

func ValidateCrateBaseURL(raw string) error {
	trimmed := strings.TrimRight(strings.TrimSpace(raw), "/")
	if trimmed == "" {
		return errors.New("base_url is required")
	}
	u, err := url.Parse(trimmed)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || strings.TrimSpace(u.Host) == "" {
		return fmt.Errorf("invalid base_url %q: must be http:// or https:// URL", raw)
	}
	return nil
}

func cleanRelPath(relPath string) (string, error) {
	slash := strings.TrimLeft(filepath.ToSlash(strings.TrimSpace(relPath)), "/")
	if slash == "" {
		return "", errors.New("empty media path")
	}
	for _, seg := range strings.Split(slash, "/") {
		if seg == "" || seg == "." || seg == ".." || strings.Contains(seg, "\\") {
			return "", fmt.Errorf("invalid media path %q", relPath)
		}
	}
	return slash, nil
}

func escapeObjectPath(key string) (string, error) {
	clean, err := cleanRelPath(key)
	if err != nil {
		return "", err
	}
	segs := strings.Split(clean, "/")
	for i, seg := range segs {
		segs[i] = url.PathEscape(seg)
	}
	return strings.Join(segs, "/"), nil
}

func (m *Manager) Save(ctx context.Context, relPath string, data []byte, contentType string) (string, error) {
	if m == nil {
		return "", errors.New("mediastore manager is nil")
	}
	cleanRel, err := cleanRelPath(relPath)
	if err != nil {
		return "", err
	}

	cfg := m.CrateConfig()
	if cfg.Enabled {
		ref, crateErr := m.saveToCrate(ctx, cfg, cleanRel, data, contentType)
		if crateErr == nil {
			return ref, nil
		}
		if !cfg.FallbackLocal || m.localDir == "" {
			return "", crateErr
		}
		localRef, localErr := m.saveLocal(cleanRel, data)
		if localErr != nil {
			return "", fmt.Errorf("crate failed (%v) and local fallback failed: %w", crateErr, localErr)
		}
		return localRef, nil
	}

	return m.saveLocal(cleanRel, data)
}

func (m *Manager) saveLocal(cleanRel string, data []byte) (string, error) {
	if m.localDir == "" {
		return "", errors.New("local media directory is not configured")
	}
	baseAbs, err := filepath.Abs(m.localDir)
	if err != nil {
		return "", fmt.Errorf("resolve local media dir: %w", err)
	}
	targetAbs, err := filepath.Abs(filepath.Join(baseAbs, filepath.FromSlash(cleanRel)))
	if err != nil || !strings.HasPrefix(targetAbs, baseAbs+string(filepath.Separator)) {
		return "", errors.New("invalid local media path")
	}
	if err := os.MkdirAll(filepath.Dir(targetAbs), 0o700); err != nil {
		return "", err
	}
	if err := os.WriteFile(targetAbs, data, 0o600); err != nil {
		return "", err
	}
	return cleanRel, nil
}

func (m *Manager) saveToCrate(ctx context.Context, cfg store.CrateConnectorConfig, cleanRel string, data []byte, contentType string) (string, error) {
	if err := ValidateCrateBaseURL(cfg.BaseURL); err != nil {
		return "", err
	}
	if strings.TrimSpace(cfg.Bucket) == "" {
		return "", errors.New("crate bucket is required")
	}
	if strings.TrimSpace(cfg.Token) == "" {
		return "", errors.New("crate bearer token is required")
	}

	objectKey := cfg.Prefix + cleanRel
	escapedKey, err := escapeObjectPath(objectKey)
	if err != nil {
		return "", err
	}
	endpoint := strings.TrimRight(cfg.BaseURL, "/") + "/api/v1/objects/" + url.PathEscape(cfg.Bucket) + "/" + escapedKey

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, endpoint, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.ContentLength = int64(len(data))
	req.Header.Set("Authorization", "Bearer "+cfg.Token)
	if strings.TrimSpace(contentType) != "" {
		req.Header.Set("Content-Type", contentType)
	} else if extCT := mime.TypeByExtension(filepath.Ext(cleanRel)); extCT != "" {
		req.Header.Set("Content-Type", extCT)
	} else {
		req.Header.Set("Content-Type", "application/octet-stream")
	}

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("upload to crate: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", fmt.Errorf("crate upload returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return CrateScheme + cfg.Bucket + "/" + objectKey, nil
}

func (m *Manager) Open(ctx context.Context, ref string) (rc io.ReadCloser, size int64, contentType string, localAbsPath string, err error) {
	if m == nil {
		return nil, 0, "", "", os.ErrNotExist
	}
	backend, bucket, key := ParseRef(ref)
	if backend == "crate" {
		return m.openFromCrate(ctx, bucket, key)
	}
	return m.openLocal(key)
}

func (m *Manager) openLocal(relPath string) (io.ReadCloser, int64, string, string, error) {
	if m.localDir == "" {
		return nil, 0, "", "", os.ErrNotExist
	}
	cleanRel, err := cleanRelPath(relPath)
	if err != nil {
		return nil, 0, "", "", os.ErrNotExist
	}
	baseAbs, err := filepath.Abs(m.localDir)
	if err != nil {
		return nil, 0, "", "", err
	}
	targetAbs, err := filepath.Abs(filepath.Join(baseAbs, filepath.FromSlash(cleanRel)))
	if err != nil || !strings.HasPrefix(targetAbs, baseAbs+string(filepath.Separator)) {
		return nil, 0, "", "", errors.New("invalid local media path")
	}
	st, err := os.Stat(targetAbs)
	if err != nil {
		return nil, 0, "", "", err
	}
	f, err := os.Open(targetAbs)
	if err != nil {
		return nil, 0, "", "", err
	}
	ct := mime.TypeByExtension(filepath.Ext(targetAbs))
	return f, st.Size(), ct, targetAbs, nil
}

func (m *Manager) openFromCrate(ctx context.Context, bucket, key string) (io.ReadCloser, int64, string, string, error) {
	cfg := m.CrateConfig()
	if err := ValidateCrateBaseURL(cfg.BaseURL); err != nil {
		return nil, 0, "", "", err
	}
	if strings.TrimSpace(cfg.Token) == "" {
		return nil, 0, "", "", errors.New("crate connector token is not configured")
	}
	if bucket == "" || key == "" {
		return nil, 0, "", "", os.ErrNotExist
	}
	escapedKey, err := escapeObjectPath(key)
	if err != nil {
		return nil, 0, "", "", err
	}

	endpoint := strings.TrimRight(cfg.BaseURL, "/") + "/api/v1/objects/" + url.PathEscape(bucket) + "/" + escapedKey
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, 0, "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.Token)

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, 0, "", "", fmt.Errorf("fetch from crate: %w", err)
	}
	if resp.StatusCode == http.StatusNotFound {
		_ = resp.Body.Close()
		return nil, 0, "", "", os.ErrNotExist
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
		return nil, 0, "", "", fmt.Errorf("crate get returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	ct := strings.TrimSpace(resp.Header.Get("Content-Type"))
	return resp.Body, resp.ContentLength, ct, "", nil
}

func (m *Manager) PresignGet(ctx context.Context, ref string, expiresSeconds int) (presignedURL string, supported bool, err error) {
	if m == nil {
		return "", false, nil
	}
	backend, bucket, key := ParseRef(ref)
	if backend != "crate" || bucket == "" || key == "" {
		return "", false, nil
	}
	cfg := m.CrateConfig()
	if ValidateCrateBaseURL(cfg.BaseURL) != nil || strings.TrimSpace(cfg.Token) == "" {
		return "", false, nil
	}
	if expiresSeconds <= 0 {
		expiresSeconds = 900
	}

	payload, _ := json.Marshal(map[string]any{
		"bucket":          bucket,
		"key":             key,
		"method":          "GET",
		"expires_seconds": expiresSeconds,
	})
	endpoint := strings.TrimRight(cfg.BaseURL, "/") + "/api/v1/presign"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", true, err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := m.testClient.Do(req)
	if err != nil {
		return "", true, fmt.Errorf("crate presign: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", true, fmt.Errorf("crate presign HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var out struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 65536)).Decode(&out); err != nil {
		return "", true, err
	}
	if strings.TrimSpace(out.URL) == "" {
		return "", true, errors.New("crate presign returned empty url")
	}
	return out.URL, true, nil
}

func (m *Manager) DeleteAccountMedia(ctx context.Context, safeAccount string) error {
	return m.DeleteChatMedia(ctx, safeAccount)
}

func (m *Manager) DeleteChatMedia(ctx context.Context, safeChat string) error {
	if m == nil || strings.TrimSpace(safeChat) == "" {
		return nil
	}
	cleanSafe, err := cleanRelPath(safeChat)
	if err != nil {
		return err
	}
	if m.localDir != "" {
		_ = os.RemoveAll(filepath.Join(m.localDir, filepath.FromSlash(cleanSafe)))
	}

	cfg := m.CrateConfig()
	if !cfg.Enabled || ValidateCrateBaseURL(cfg.BaseURL) != nil || strings.TrimSpace(cfg.Token) == "" || strings.TrimSpace(cfg.Bucket) == "" {
		return nil
	}

	prefix := cfg.Prefix + cleanSafe + "/"
	cursor := ""
	for {
		listURL := fmt.Sprintf("%s/api/v1/objects/%s?prefix=%s&limit=500",
			strings.TrimRight(cfg.BaseURL, "/"),
			url.PathEscape(cfg.Bucket),
			url.QueryEscape(prefix),
		)
		if cursor != "" {
			listURL += "&cursor=" + url.QueryEscape(cursor)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, listURL, nil)
		if err != nil {
			return nil
		}
		req.Header.Set("Authorization", "Bearer "+cfg.Token)
		resp, err := m.testClient.Do(req)
		if err != nil {
			return nil
		}
		if resp.StatusCode != http.StatusOK {
			_ = resp.Body.Close()
			return nil
		}
		var listRes struct {
			Objects []struct {
				Key string `json:"key"`
			} `json:"objects"`
			NextCursor string `json:"next_cursor"`
			HasMore    bool   `json:"has_more"`
		}
		decErr := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&listRes)
		_ = resp.Body.Close()
		if decErr != nil {
			return nil
		}

		for _, obj := range listRes.Objects {
			escapedKey, escErr := escapeObjectPath(obj.Key)
			if escErr != nil {
				continue
			}
			delURL := strings.TrimRight(cfg.BaseURL, "/") + "/api/v1/objects/" + url.PathEscape(cfg.Bucket) + "/" + escapedKey
			dReq, dErr := http.NewRequestWithContext(ctx, http.MethodDelete, delURL, nil)
			if dErr != nil {
				continue
			}
			dReq.Header.Set("Authorization", "Bearer "+cfg.Token)
			dResp, dErr := m.testClient.Do(dReq)
			if dErr != nil {
				continue
			}
			_ = dResp.Body.Close()
			if dResp.StatusCode == http.StatusForbidden {

				return nil
			}
		}

		if !listRes.HasMore || listRes.NextCursor == "" || len(listRes.Objects) == 0 {
			break
		}
		cursor = listRes.NextCursor
	}
	return nil
}

func (m *Manager) TestCrateConnection(ctx context.Context, cfg store.CrateConnectorConfig) TestResult {
	start := time.Now()
	norm := cfg.Normalize()
	if err := ValidateCrateBaseURL(norm.BaseURL); err != nil {
		return TestResult{
			OK:      false,
			Message: err.Error(),
			Error:   err.Error(),
		}
	}
	if strings.TrimSpace(norm.Bucket) == "" {
		return TestResult{OK: false, Message: "bucket is required", Error: "bucket is required"}
	}
	if strings.TrimSpace(norm.Token) == "" {
		return TestResult{OK: false, Message: "bearer token is required", Error: "bearer token is required"}
	}

	healthReq, err := http.NewRequestWithContext(ctx, http.MethodGet, norm.BaseURL+"/health", nil)
	if err != nil {
		return TestResult{OK: false, Message: err.Error(), Error: err.Error()}
	}
	healthResp, err := m.testClient.Do(healthReq)
	if err != nil {
		return TestResult{
			OK:        false,
			LatencyMS: time.Since(start).Milliseconds(),
			Message:   fmt.Sprintf("failed to reach %s: %v", norm.BaseURL, err),
			Error:     err.Error(),
		}
	}
	var healthBody struct {
		Status      string `json:"status"`
		S3Connected bool   `json:"s3_connected"`
	}
	_ = json.NewDecoder(io.LimitReader(healthResp.Body, 65536)).Decode(&healthBody)
	_ = healthResp.Body.Close()
	if healthResp.StatusCode != http.StatusOK {
		msg := fmt.Sprintf("health check returned HTTP %d", healthResp.StatusCode)
		return TestResult{OK: false, LatencyMS: time.Since(start).Milliseconds(), Message: msg, Error: msg}
	}

	bucketsReq, err := http.NewRequestWithContext(ctx, http.MethodGet, norm.BaseURL+"/api/v1/buckets", nil)
	if err != nil {
		return TestResult{OK: false, LatencyMS: time.Since(start).Milliseconds(), S3Connected: healthBody.S3Connected, Message: err.Error(), Error: err.Error()}
	}
	bucketsReq.Header.Set("Authorization", "Bearer "+norm.Token)

	bucketsResp, err := m.testClient.Do(bucketsReq)
	if err != nil {
		return TestResult{
			OK:          false,
			LatencyMS:   time.Since(start).Milliseconds(),
			S3Connected: healthBody.S3Connected,
			Message:     fmt.Sprintf("buckets check failed: %v", err),
			Error:       err.Error(),
		}
	}
	defer bucketsResp.Body.Close()

	if bucketsResp.StatusCode == http.StatusUnauthorized || bucketsResp.StatusCode == http.StatusForbidden {
		msg := fmt.Sprintf("token rejected by Crate (HTTP %d)", bucketsResp.StatusCode)
		return TestResult{
			OK:          false,
			LatencyMS:   time.Since(start).Milliseconds(),
			S3Connected: healthBody.S3Connected,
			Message:     msg,
			Error:       msg,
		}
	}
	if bucketsResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(bucketsResp.Body, 4096))
		msg := fmt.Sprintf("Crate buckets returned HTTP %d: %s", bucketsResp.StatusCode, strings.TrimSpace(string(body)))
		return TestResult{
			OK:          false,
			LatencyMS:   time.Since(start).Milliseconds(),
			S3Connected: healthBody.S3Connected,
			Message:     msg,
			Error:       msg,
		}
	}

	var bucketsBody struct {
		Buckets []struct {
			Name string `json:"name"`
		} `json:"buckets"`
	}
	if err := json.NewDecoder(io.LimitReader(bucketsResp.Body, 256*1024)).Decode(&bucketsBody); err != nil {
		msg := fmt.Sprintf("invalid buckets JSON: %v", err)
		return TestResult{
			OK:          false,
			LatencyMS:   time.Since(start).Milliseconds(),
			S3Connected: healthBody.S3Connected,
			Message:     msg,
			Error:       msg,
		}
	}

	names := make([]string, 0, len(bucketsBody.Buckets))
	bucketFound := false
	for _, b := range bucketsBody.Buckets {
		names = append(names, b.Name)
		if b.Name == norm.Bucket {
			bucketFound = true
		}
	}

	latency := time.Since(start).Milliseconds()
	if !healthBody.S3Connected {
		return TestResult{
			OK:               false,
			LatencyMS:        latency,
			S3Connected:      false,
			Buckets:          names,
			BucketAccessible: bucketFound,
			Message:          "Crate is reachable, but S3 storage backend is disconnected",
			Error:            "s3_disconnected",
		}
	}
	if !bucketFound {
		return TestResult{
			OK:               false,
			LatencyMS:        latency,
			S3Connected:      true,
			Buckets:          names,
			BucketAccessible: false,
			Message:          fmt.Sprintf("Target bucket %q is not accessible by this token", norm.Bucket),
			Error:            "bucket_not_accessible",
		}
	}

	return TestResult{
		OK:               true,
		LatencyMS:        latency,
		S3Connected:      true,
		Buckets:          names,
		BucketAccessible: true,
		Message:          fmt.Sprintf("Connected to Crate (%dms) · bucket %q ready", latency, norm.Bucket),
	}
}
