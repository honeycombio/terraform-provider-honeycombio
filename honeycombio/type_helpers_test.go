package honeycombio

import (
	"regexp"
	"testing"

	honeycombio "github.com/honeycombio/terraform-provider-honeycombio/client"
)

func TestRecipientFilter_IsMatch(t *testing.T) {
	emailRcpt := honeycombio.Recipient{
		ID:   "email-1",
		Type: honeycombio.RecipientTypeEmail,
		Details: honeycombio.RecipientDetails{
			EmailAddress: "alerts@example.com",
		},
	}
	slackRcpt := honeycombio.Recipient{
		ID:   "slack-1",
		Type: honeycombio.RecipientTypeSlack,
		Details: honeycombio.RecipientDetails{
			SlackChannel: "#alerts",
		},
	}
	webhookRcpt := honeycombio.Recipient{
		ID:   "webhook-1",
		Type: honeycombio.RecipientTypeWebhook,
		Details: honeycombio.RecipientDetails{
			WebhookName: "shared-name",
			WebhookURL:  "https://example.com/hook",
		},
	}
	msTeamsWorkflowRcpt := honeycombio.Recipient{
		ID:   "msteams-wf-1",
		Type: honeycombio.RecipientTypeMSTeamsWorkflow,
		Details: honeycombio.RecipientDetails{
			WebhookName: "shared-name",
			WebhookURL:  "https://example.com/hook",
		},
	}

	tests := []struct {
		name      string
		filter    *recipientFilter
		recipient honeycombio.Recipient
		want      bool
	}{
		{
			name:      "nil filter matches any recipient",
			filter:    nil,
			recipient: emailRcpt,
			want:      true,
		},
		{
			name:      "type-only filter matches same type",
			filter:    &recipientFilter{Type: honeycombio.RecipientTypeEmail},
			recipient: emailRcpt,
			want:      true,
		},
		{
			name:      "type-only filter rejects different type",
			filter:    &recipientFilter{Type: honeycombio.RecipientTypeEmail},
			recipient: slackRcpt,
			want:      false,
		},
		{
			name: "type and value filter matches same type and value",
			filter: &recipientFilter{
				Type:  honeycombio.RecipientTypeMSTeamsWorkflow,
				Value: honeycombio.ToPtr("shared-name"),
			},
			recipient: msTeamsWorkflowRcpt,
			want:      true,
		},
		{
			name: "type and value filter rejects different type with same value",
			filter: &recipientFilter{
				Type:  honeycombio.RecipientTypeMSTeamsWorkflow,
				Value: honeycombio.ToPtr("shared-name"),
			},
			recipient: webhookRcpt,
			want:      false,
		},
		{
			name: "type and regex filter rejects different type with matching value",
			filter: &recipientFilter{
				Type:       honeycombio.RecipientTypeWebhook,
				ValueRegex: regexp.MustCompile("^shared-"),
			},
			recipient: msTeamsWorkflowRcpt,
			want:      false,
		},
		{
			name: "empty type preserves value-only matching",
			filter: &recipientFilter{
				Value: honeycombio.ToPtr("alerts@example.com"),
			},
			recipient: emailRcpt,
			want:      true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.filter.IsMatch(tc.recipient); got != tc.want {
				t.Fatalf("IsMatch() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestExpandRecipientFilter_PreservesMatchType(t *testing.T) {
	raw := []any{
		map[string]any{
			"name":  "name",
			"value": "Teams Alerts",
		},
	}

	got := expandRecipientFilter(honeycombio.RecipientTypeMSTeamsWorkflow, raw)
	if got == nil {
		t.Fatal("expandRecipientFilter() returned nil")
	}
	if got.Type != honeycombio.RecipientTypeMSTeamsWorkflow {
		t.Fatalf("Type = %q, want %q", got.Type, honeycombio.RecipientTypeMSTeamsWorkflow)
	}

	fallback := expandRecipientFilter("", raw)
	if fallback == nil {
		t.Fatal("expandRecipientFilter() with empty matchType returned nil")
	}
	if fallback.Type != honeycombio.RecipientTypeWebhook {
		t.Fatalf("fallback Type = %q, want %q", fallback.Type, honeycombio.RecipientTypeWebhook)
	}
}
