package api

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/llm/data"
	"github.com/mayswind/ezbookkeeping/pkg/llm/provider/openai"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

//go:embed ai_model_test_receipt.png
var aiModelTestReceipt []byte

var (
	errAIModelAuthentication  = errors.New("model API authentication failed")
	errAIModelUnavailable     = errors.New("model API or model was not found")
	errAIModelRateLimited     = errors.New("model API rate limit")
	errAIModelInvalidResponse = errors.New("model API returned an invalid response")
)

type userAIModel struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	URL          string `json:"url"`
	Model        string `json:"model"`
	EncryptedKey string `json:"encryptedKey"`
	Tested       bool   `json:"tested"`
}

type userAISettings struct {
	Models    []userAIModel `json:"models"`
	Selection string        `json:"selection"`
}

type userAIModelUpdate struct {
	Action string `json:"action" binding:"required,oneof=save test select delete disable default"`
	ID     string `json:"id" binding:"max=32"`
	Name   string `json:"name" binding:"max=80"`
	URL    string `json:"url" binding:"max=512"`
	Model  string `json:"model" binding:"max=128"`
	APIKey string `json:"apiKey" binding:"max=512"`
}

var aiModelDeniedNetworks = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"), netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001::/23"), netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"), netip.MustParsePrefix("3fff::/20"),
}

var aiModelGlobalIPv6 = netip.MustParsePrefix("2000::/3")

func isPublicAIModelAddress(address netip.Addr) bool {
	address = address.Unmap()
	if !address.IsGlobalUnicast() || address.IsPrivate() || (address.Is6() && !aiModelGlobalIPv6.Contains(address)) {
		return false
	}
	for _, network := range aiModelDeniedNetworks {
		if network.Contains(address) {
			return false
		}
	}
	return true
}

func validAIModelURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.User != nil || parsed.Hostname() == "" ||
		parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" || (parsed.Port() != "" && parsed.Port() != "443") {
		return false
	}
	host := strings.TrimSuffix(strings.ToLower(parsed.Hostname()), ".")
	if ip, err := netip.ParseAddr(host); err == nil {
		return isPublicAIModelAddress(ip)
	}
	return strings.Contains(host, ".") && !strings.HasSuffix(host, ".local") &&
		!strings.HasSuffix(host, ".localhost") && !strings.HasSuffix(host, ".internal")
}

func dialPublicAIModel(ctx context.Context, network, endpoint string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(endpoint)
	if err != nil || port != "443" {
		return nil, errors.New("invalid model endpoint")
	}
	addresses, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil || len(addresses) == 0 {
		return nil, errors.New("model endpoint cannot be resolved")
	}
	for _, address := range addresses {
		if !isPublicAIModelAddress(address) {
			return nil, errors.New("model endpoint must resolve only to public addresses")
		}
	}
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	for _, address := range addresses {
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(address.String(), port))
		if err == nil {
			return conn, nil
		}
	}
	return nil, errors.New("model endpoint connection failed")
}

func userAIModelCipher() (cipher.AEAD, error) {
	path := os.Getenv("EBK_USER_AI_MODEL_KEY_FILE")
	if path == "" {
		return nil, errors.New("model encryption key file is not configured")
	}
	key, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil || len(key) != 32 {
		return nil, errors.New("model encryption key must contain 32 bytes")
	}
	return cipher.NewGCMWithRandomNonce(block)
}

func loadUserAISettings(c core.Context, uid int64) (*models.UserAIModelSettings, userAISettings, error) {
	state := userAISettings{Models: []userAIModel{}}
	row, err := services.UserAIModels.Get(c, uid)
	if err == nil && len(row.Content) > 0 {
		err = json.Unmarshal(row.Content, &state)
	}
	return row, state, err
}

func (s userAISettings) index(id string) int {
	for i, model := range s.Models {
		if model.ID == id {
			return i
		}
	}
	return -1
}

func (a *LargeLanguageModelsApi) globalImageRecognitionEnabled() bool {
	config := a.CurrentConfig()
	return config.TransactionFromAIImageRecognition && config.ReceiptImageRecognitionLLMConfig != nil &&
		config.ReceiptImageRecognitionLLMConfig.LLMProvider != ""
}

func (a *LargeLanguageModelsApi) userImageRecognitionEnabled(state userAISettings) bool {
	if state.Selection == "" {
		return a.globalImageRecognitionEnabled()
	}
	if state.index(state.Selection) < 0 {
		return false
	}
	_, err := userAIModelCipher()
	return err == nil
}

func (a *LargeLanguageModelsApi) userAISettingsResponse(state userAISettings) map[string]any {
	entries := make([]map[string]any, 0, len(state.Models))
	for _, item := range state.Models {
		entries = append(entries, map[string]any{
			"id": item.ID, "name": item.Name, "url": item.URL, "model": item.Model,
			"hasKey": item.EncryptedKey != "", "tested": item.Tested,
		})
	}
	_, keyErr := userAIModelCipher()
	return map[string]any{"models": entries, "selection": state.Selection, "available": keyErr == nil, "imageEnabled": a.userImageRecognitionEnabled(state)}
}

func (a *LargeLanguageModelsApi) UserAIModelSettingsHandler(c *core.WebContext) (any, *errs.Error) {
	_, state, err := loadUserAISettings(c, c.GetCurrentUid())
	if err != nil {
		return nil, errs.ErrOperationFailed
	}
	return a.userAISettingsResponse(state), nil
}

func (a *LargeLanguageModelsApi) UserAIModelUpdateHandler(c *core.WebContext) (any, *errs.Error) {
	uid := c.GetCurrentUid()
	user, err := a.users.GetUserById(c, uid)
	if err != nil || user == nil {
		return nil, errs.ErrUserNotFound
	}
	if user.FeatureRestriction.Contains(core.USER_FEATURE_RESTRICTION_TYPE_CREATE_TRANSACTION_FROM_AI_IMAGE_RECOGNITION) {
		return nil, errs.ErrNotPermittedToPerformThisAction
	}
	cipher, err := userAIModelCipher()
	if err != nil {
		return nil, errs.ErrLargeLanguageModelProviderNotEnabled
	}
	var req userAIModelUpdate
	if c.ShouldBindJSON(&req) != nil {
		return nil, errs.ErrParameterInvalid
	}
	// Do not allow multiline provider keys to enter the Authorization header.
	if strings.ContainsAny(req.APIKey, "\r\n\x00") {
		return nil, errs.ErrParameterInvalid
	}
	row, state, err := loadUserAISettings(c, uid)
	if err != nil {
		return nil, errs.ErrOperationFailed
	}
	index := state.index(req.ID)
	var test *models.RecognizedTransactionResult
	switch req.Action {
	case "save":
		req.Name = strings.TrimSpace(req.Name)
		req.URL = strings.TrimSpace(req.URL)
		req.Model = strings.TrimSpace(req.Model)
		req.APIKey = strings.TrimSpace(req.APIKey)
		if req.Name == "" || req.Model == "" || !validAIModelURL(req.URL) || (req.ID != "" && index < 0) {
			return nil, errs.ErrParameterInvalid
		}
		item := userAIModel{Name: req.Name, URL: req.URL, Model: req.Model}
		if index >= 0 {
			original := state.Models[index]
			item.ID, item.EncryptedKey = original.ID, original.EncryptedKey
			changed := item.URL != original.URL || item.Model != original.Model || req.APIKey != ""
			if changed && state.Selection == req.ID {
				return nil, errs.ErrParameterInvalid
			}
			item.Tested = original.Tested && !changed
		} else {
			if len(state.Models) >= 20 || req.APIKey == "" {
				return nil, errs.ErrParameterInvalid
			}
			id := make([]byte, 16)
			if _, err := rand.Read(id); err != nil {
				return nil, errs.ErrOperationFailed
			}
			item.ID = hex.EncodeToString(id)
		}
		if req.APIKey != "" {
			aad := []byte(utils.Int64ToString(uid) + ":" + item.ID)
			item.EncryptedKey = base64.StdEncoding.EncodeToString(cipher.Seal(nil, nil, []byte(req.APIKey), aad))
		}
		if index >= 0 {
			state.Models[index] = item
		} else {
			state.Models = append(state.Models, item)
		}
	case "test":
		if index < 0 {
			return nil, errs.ErrParameterInvalid
		}
		request := &data.LargeLanguageModelRequest{
			SystemPrompt: "Extract this synthetic receipt. Return a JSON object with type (expense), amount (decimal string), time (YYYY-MM-DD HH:mm:ss) and description (merchant).",
			UserPrompt:   aiModelTestReceipt, UserPromptType: data.LARGE_LANGUAGE_MODEL_REQUEST_PROMPT_TYPE_IMAGE_URL,
			UserPromptContentType: "image/png",
		}
		response, err := queryUserAIModel(c, uid, state.Models[index], request)
		if err != nil {
			failure := "connection"
			switch {
			case errors.Is(err, errAIModelAuthentication):
				failure = "authentication"
			case errors.Is(err, errAIModelUnavailable):
				failure = "unavailable"
			case errors.Is(err, errAIModelRateLimited):
				failure = "rateLimit"
			case errors.Is(err, errAIModelInvalidResponse):
				failure = "response"
			case errors.Is(err, context.DeadlineExceeded):
				failure = "timeout"
			}
			result := a.userAISettingsResponse(state)
			result["testFailure"] = failure
			return result, nil
		}
		if json.Unmarshal([]byte(response.Content), &test) != nil || test == nil ||
			test.Amount != "23.45" || !strings.Contains(test.Time, "2026-12-30") ||
			!strings.Contains(test.Time, "13:20") || !strings.Contains(strings.ToLower(test.Description), "demo market") {
			result := a.userAISettingsResponse(state)
			result["testFailure"] = "receipt"
			return result, nil
		}
		state.Models[index].Tested = true
	case "select":
		if index < 0 || !state.Models[index].Tested {
			return nil, errs.ErrParameterInvalid
		}
		state.Selection = req.ID
	case "delete":
		if index < 0 || req.ID == state.Selection {
			return nil, errs.ErrParameterInvalid
		}
		state.Models = append(state.Models[:index], state.Models[index+1:]...)
	case "disable":
		state.Selection = "off"
	case "default":
		state.Selection = ""
	}
	content, err := json.Marshal(state)
	if err != nil || services.UserAIModels.Save(c, row, content) != nil {
		return nil, errs.ErrOperationFailed
	}
	result := a.userAISettingsResponse(state)
	if test != nil {
		result["test"] = map[string]string{"amount": test.Amount, "time": test.Time, "description": test.Description}
	}
	return result, nil
}

func queryUserAIModel(c core.Context, uid int64, model userAIModel, request *data.LargeLanguageModelRequest) (*data.LargeLanguageModelTextualResponse, error) {
	if !validAIModelURL(model.URL) {
		return nil, errors.New("invalid public model endpoint")
	}
	cipher, err := userAIModelCipher()
	if err != nil {
		return nil, err
	}
	encrypted, err := base64.StdEncoding.DecodeString(model.EncryptedKey)
	if err != nil {
		return nil, err
	}
	key, err := cipher.Open(nil, nil, encrypted, []byte(utils.Int64ToString(uid)+":"+model.ID))
	if err != nil {
		return nil, err
	}
	adapter := openai.NewOpenAICompatibleChatCompletionsAdapter(model.URL, string(key), model.Model)
	req, err := adapter.BuildTextualRequest(c, uid, request, data.LARGE_LANGUAGE_MODEL_RESPONSE_FORMAT_JSON)
	if err != nil {
		return nil, err
	}
	transport := &http.Transport{DialContext: dialPublicAIModel, TLSHandshakeTimeout: 8 * time.Second}
	defer transport.CloseIdleConnections()
	client := &http.Client{
		Transport: transport, Timeout: 60 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	result, err := client.Do(req.WithContext(c))
	if err != nil {
		return nil, err
	}
	defer result.Body.Close()
	switch result.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, errAIModelAuthentication
	case http.StatusNotFound:
		return nil, errAIModelUnavailable
	case http.StatusTooManyRequests:
		return nil, errAIModelRateLimited
	default:
		return nil, errAIModelInvalidResponse
	}
	const responseLimit = 1024 * 1024
	body, err := io.ReadAll(io.LimitReader(result.Body, responseLimit+1))
	if err != nil || len(body) > responseLimit {
		return nil, errAIModelInvalidResponse
	}
	var envelope struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if json.Unmarshal(body, &envelope) != nil || len(envelope.Choices) == 0 {
		return nil, errAIModelInvalidResponse
	}
	response := &data.LargeLanguageModelTextualResponse{Content: envelope.Choices[0].Message.Content}
	response.Content = strings.TrimSpace(response.Content)
	response.Content = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(response.Content, "```json"), "```"))
	return response, nil
}
