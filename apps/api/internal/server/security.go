package server

import (
	"runtime"

	"github.com/gofiber/fiber/v3"

	"github.com/reaganiwadha/adytus/apps/api/internal/llm"
)

type securityRow struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	State    string `json:"state"`
	Summary  string `json:"summary"`
	Detail   string `json:"detail"`
	Evidence string `json:"evidence,omitempty"`
}

// securityStatus is GET /api/security/status. It reports the active
// deployment's real cryptographic boundaries across Client, Server,
// Inference GPU, and Chat Storage without overclaiming unimplemented checks.
func (s *Server) securityStatus(c fiber.Ctx) error {
	cat := s.LLM.Current().Catalog
	visible := visibleModels(cat.Models, s.ollamaActive(c.Context()))

	hasNear := false
	hasOllama := false
	hasOpenRouter := false
	for _, m := range visible {
		switch m.Provider {
		case llm.NearAI:
			hasNear = true
		case llm.Ollama:
			hasOllama = true
		case llm.OpenRouter:
			hasOpenRouter = true
		}
	}

	deployment := "hosted"
	if hasOllama && !hasNear && !hasOpenRouter {
		deployment = "local-ollama"
	} else if !s.Config.CookieSecure {
		deployment = "local"
	}

	var gpuState, gpuSummary, gpuDetail, gpuEvidence string
	switch {
	case hasNear && !hasOpenRouter && !hasOllama:
		gpuState = "attested"
		gpuSummary = "NEAR AI Cloud TEE (Intel TDX + NVIDIA CC)"
		gpuDetail = "Prompts travel over TLS to NEAR AI Cloud confidential-computing enclaves. Each reply records a signed receipt over the exact SHA-256 request and response bytes."
		gpuEvidence = "Signature recovery, exact-byte SHA-256 hash match, and TDX report_data nonce check run automatically. Full Intel/NVIDIA cert chains can be verified with the CLI."
	case hasNear:
		gpuState = "attested"
		gpuSummary = "Mixed routing (NEAR AI TEE + other configured providers)"
		gpuDetail = "Models badged 'Powered by NEAR AI' run inside confidential-computing enclaves with per-call signed receipts. Other models follow their provider's privacy policy (local Ollama or OpenRouter ZDR)."
		gpuEvidence = "Check the model badge and per-reply Proof link to inspect which route handled a message."
	case hasOllama && !hasOpenRouter:
		gpuState = "local"
		gpuSummary = "Local Ollama (prompts never leave your host)"
		gpuDetail = "All enabled models run against your local Ollama endpoint on this deployment."
		gpuEvidence = "No external model provider is contacted during inference."
	default:
		gpuState = "standard"
		gpuSummary = "Zero-Data-Retention provider routing (OpenRouter ZDR)"
		gpuDetail = "Every OpenRouter request enforces provider.data_collection=deny and zdr=true, though inference is not hardware-attested."
		gpuEvidence = "Switch to a NEAR AI TEE model or local Ollama for attested or host-local inference."
	}

	clientDetail := "Your browser communicates over HTTPS with HttpOnly, SameSite=Strict session cookies. No decrypted chat history is stored in localStorage."
	if !s.Config.CookieSecure {
		clientDetail = "Running on a local HTTP origin (COOKIE_SECURE=false). Session cookies remain HttpOnly and SameSite=Strict; use HTTPS in production."
	}

	rows := []securityRow{
		{
			ID:       "client",
			Label:    "Client",
			State:    "protected",
			Summary:  "TLS transport + HttpOnly cookie-sealed session",
			Detail:   clientDetail,
			Evidence: "Cookie token derives an HKDF-SHA256 key that seals your Master Key in API memory.",
		},
		{
			ID:       "server",
			Label:    "Server",
			State:    "protected",
			Summary:  "Volatile RAM only; zero-knowledge at rest",
			Detail:   "The Go API unwraps your Master Key in volatile RAM only for active requests and zeroes keys on handler exit. Restarting the server wipes all sessions. Outbound Go TLS 1.3 supports hybrid post-quantum key exchange (X25519MLKEM768) when peers support it.",
			Evidence: "Plaintext prompts and tool files pass through server RAM during live requests and are never written unencrypted to disk or logs.",
		},
		{
			ID:       "inference_gpu",
			Label:    "Inference GPU",
			State:    gpuState,
			Summary:  gpuSummary,
			Detail:   gpuDetail,
			Evidence: gpuEvidence,
		},
		{
			ID:       "chat_storage",
			Label:    "Chat storage",
			State:    "protected",
			Summary:  "XChaCha20-Poly1305 per-object envelope encryption (zero RSA)",
			Detail:   "Personal chats, messages, and S3 files each get a random 256-bit DEK wrapped with your personal Master Key (derived via Argon2id). Shared organization files and templates use a versioned per-organization key wrapped with SERVER_KEY.",
			Evidence: "Personal vaults remain zero-knowledge at rest; organization shared files and templates are server-managed so authorized members can collaborate.",
		},
	}

	return c.JSON(fiber.Map{
		"deployment":          deployment,
		"cipher":              "XChaCha20-Poly1305 (256-bit)",
		"kdf":                 "Argon2id (t=3, m=64 MiB, p=4) + HKDF-SHA256",
		"pq_ready_at_rest":    true,
		"go_tls_pq_supported": true,
		"go_version":          runtime.Version(),
		"rows":                rows,
	})
}
