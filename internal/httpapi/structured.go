package httpapi

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/zenkiet/zenloom/internal/llm"
)

type validator interface {
	Validate() []string
}

// structured calls the LLM, decodes JSON into out, validates, and retries once
// when either decoding or validation fails. The retry feeds the previous failure
// back into the prompt so the model can self-correct.
func structured[T validator](ctx context.Context, c *llm.Client, model, system, user string, out *T) error {
	raw, err := c.Chat(ctx, model, system, user)
	if err != nil {
		return err
	}
	if decodeErr := json.Unmarshal([]byte(raw), out); decodeErr != nil {
		return retry(ctx, c, model, system, user, []string{"invalid JSON: " + decodeErr.Error()}, out)
	}
	if issues := (*out).Validate(); len(issues) > 0 {
		return retry(ctx, c, model, system, user, issues, out)
	}
	return nil
}

func retry[T validator](ctx context.Context, c *llm.Client, model, system, user string, issues []string, out *T) error {
	raw, err := c.Chat(ctx, model, system, retryPrompt(user, issues))
	if err != nil {
		return err
	}
	if err := json.Unmarshal([]byte(raw), out); err != nil {
		return fmt.Errorf("retry decode: %w", err)
	}
	if issues := (*out).Validate(); len(issues) > 0 {
		return fmt.Errorf("retry validation failed: %v", issues)
	}
	return nil
}

func retryPrompt(user string, issues []string) string {
	return fmt.Sprintf(
		"%s\n\n--- Your previous output FAILED validation: %v\nReturn ONLY valid JSON matching the schema.",
		user, issues,
	)
}
