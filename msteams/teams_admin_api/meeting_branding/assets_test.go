package meetingbranding_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/meeting_branding"
)

func TestUnitBrandingLocalBuildersMatchTypedSetters(t *testing.T) {
	t.Parallel()

	fixture := struct {
		Cases []struct {
			Name, Kind, URI string
			Rejected        bool
			Wire            json.RawMessage
		}
	}{
		Cases: []struct {
			Name, Kind, URI string
			Rejected        bool
			Wire            json.RawMessage
		}{

			{
				Name:     "image-https",
				Kind:     "image",
				URI:      "https://example.invalid/image.png",
				Rejected: false,
				Wire:     json.RawMessage("{\"Id\":\"fixture-image\",\"Identity\":null,\"ImageUri\":\"https://example.invalid/image.png\",\"IsHidden\":null,\"IsRequired\":null,\"Name\":\"Fixture\",\"Order\":-1}"),
			},

			{
				Name:     "image-uppercase",
				Kind:     "image",
				URI:      "HTTPS://example.invalid/image.png",
				Rejected: false,
				Wire:     json.RawMessage("{\"Id\":\"fixture-image\",\"Identity\":null,\"ImageUri\":\"HTTPS://example.invalid/image.png\",\"IsHidden\":null,\"IsRequired\":null,\"Name\":\"Fixture\",\"Order\":-1}"),
			},

			{
				Name:     "image-http",
				Kind:     "image",
				URI:      "http://example.invalid/image.png",
				Rejected: true,
			},

			{
				Name:     "image-relative",
				Kind:     "image",
				URI:      "image.png",
				Rejected: true,
			},

			{
				Name:     "image-empty",
				Kind:     "image",
				URI:      "",
				Rejected: true,
			},

			{
				Name:     "image-empty-https",
				Kind:     "image",
				URI:      "https://",
				Rejected: true,
			},

			{
				Name:     "image-space",
				Kind:     "image",
				URI:      "https:// ",
				Rejected: false,
				Wire:     json.RawMessage("{\"Id\":\"fixture-image\",\"Identity\":null,\"ImageUri\":\"https:// \",\"IsHidden\":null,\"IsRequired\":null,\"Name\":\"Fixture\",\"Order\":-1}"),
			},

			{
				Name:     "image-over-1024",
				Kind:     "image",
				URI:      "https://example.invalid/" + strings.Repeat("a", 2048),
				Rejected: false,
				Wire:     json.RawMessage("{\"Id\":\"fixture-image\",\"Identity\":null,\"ImageUri\":\"https://example.invalid/" + strings.Repeat("a", 2048) + "\",\"IsHidden\":null,\"IsRequired\":null,\"Name\":\"Fixture\",\"Order\":-1}"),
			},

			{
				Name:     "image-final-newline",
				Kind:     "image",
				URI:      "https://example.invalid/image.png\n",
				Rejected: false,
				Wire:     json.RawMessage("{\"Id\":\"fixture-image\",\"Identity\":null,\"ImageUri\":\"https://example.invalid/image.png\\n\",\"IsHidden\":null,\"IsRequired\":null,\"Name\":\"Fixture\",\"Order\":-1}"),
			},

			{
				Name:     "image-interior-newline",
				Kind:     "image",
				URI:      "https://example.invalid/image\n.png",
				Rejected: true,
			},

			{
				Name:     "slate-https",
				Kind:     "slate",
				URI:      "https://example.invalid/image.png",
				Rejected: false,
				Wire:     json.RawMessage("{\"Id\":\"fixture-slate\",\"Identity\":null,\"IsDefault\":null,\"Name\":\"Fixture\",\"NdiImageUri\":\"https://example.invalid/image.png\"}"),
			},

			{
				Name:     "slate-uppercase",
				Kind:     "slate",
				URI:      "HTTPS://example.invalid/image.png",
				Rejected: false,
				Wire:     json.RawMessage("{\"Id\":\"fixture-slate\",\"Identity\":null,\"IsDefault\":null,\"Name\":\"Fixture\",\"NdiImageUri\":\"HTTPS://example.invalid/image.png\"}"),
			},

			{
				Name:     "slate-http",
				Kind:     "slate",
				URI:      "http://example.invalid/image.png",
				Rejected: true,
			},

			{
				Name:     "slate-relative",
				Kind:     "slate",
				URI:      "image.png",
				Rejected: true,
			},

			{
				Name:     "slate-empty",
				Kind:     "slate",
				URI:      "",
				Rejected: true,
			},

			{
				Name:     "slate-empty-https",
				Kind:     "slate",
				URI:      "https://",
				Rejected: true,
			},

			{
				Name:     "slate-space",
				Kind:     "slate",
				URI:      "https:// ",
				Rejected: false,
				Wire:     json.RawMessage("{\"Id\":\"fixture-slate\",\"Identity\":null,\"IsDefault\":null,\"Name\":\"Fixture\",\"NdiImageUri\":\"https:// \"}"),
			},

			{
				Name:     "slate-over-1024",
				Kind:     "slate",
				URI:      "https://example.invalid/" + strings.Repeat("a", 2048),
				Rejected: false,
				Wire:     json.RawMessage("{\"Id\":\"fixture-slate\",\"Identity\":null,\"IsDefault\":null,\"Name\":\"Fixture\",\"NdiImageUri\":\"https://example.invalid/" + strings.Repeat("a", 2048) + "\"}"),
			},

			{
				Name:     "slate-final-newline",
				Kind:     "slate",
				URI:      "https://example.invalid/image.png\n",
				Rejected: false,
				Wire:     json.RawMessage("{\"Id\":\"fixture-slate\",\"Identity\":null,\"IsDefault\":null,\"Name\":\"Fixture\",\"NdiImageUri\":\"https://example.invalid/image.png\\n\"}"),
			},

			{
				Name:     "slate-interior-newline",
				Kind:     "slate",
				URI:      "https://example.invalid/image\n.png",
				Rejected: true,
			},

			{
				Name:     "reaction-https",
				Kind:     "reaction",
				URI:      "https://example.invalid/image.png",
				Rejected: false,
				Wire:     json.RawMessage("{\"BrandedDisplayName\":null,\"Id\":\"fixture-reaction\",\"Identity\":null,\"ReactionImageUrl\":\"https://example.invalid/image.png\",\"ReactionSpriteImageUrl\":null,\"ReactionType\":\"FutureReaction\"}"),
			},

			{
				Name:     "reaction-uppercase",
				Kind:     "reaction",
				URI:      "HTTPS://example.invalid/image.png",
				Rejected: false,
				Wire:     json.RawMessage("{\"BrandedDisplayName\":null,\"Id\":\"fixture-reaction\",\"Identity\":null,\"ReactionImageUrl\":\"HTTPS://example.invalid/image.png\",\"ReactionSpriteImageUrl\":null,\"ReactionType\":\"FutureReaction\"}"),
			},

			{
				Name:     "reaction-http",
				Kind:     "reaction",
				URI:      "http://example.invalid/image.png",
				Rejected: true,
			},

			{
				Name:     "reaction-relative",
				Kind:     "reaction",
				URI:      "image.png",
				Rejected: true,
			},

			{
				Name:     "reaction-empty",
				Kind:     "reaction",
				URI:      "",
				Rejected: true,
			},

			{
				Name:     "reaction-empty-https",
				Kind:     "reaction",
				URI:      "https://",
				Rejected: true,
			},

			{
				Name:     "reaction-space",
				Kind:     "reaction",
				URI:      "https:// ",
				Rejected: false,
				Wire:     json.RawMessage("{\"BrandedDisplayName\":null,\"Id\":\"fixture-reaction\",\"Identity\":null,\"ReactionImageUrl\":\"https:// \",\"ReactionSpriteImageUrl\":null,\"ReactionType\":\"FutureReaction\"}"),
			},

			{
				Name:     "reaction-over-1024",
				Kind:     "reaction",
				URI:      "https://example.invalid/" + strings.Repeat("a", 2048),
				Rejected: false,
				Wire:     json.RawMessage("{\"BrandedDisplayName\":null,\"Id\":\"fixture-reaction\",\"Identity\":null,\"ReactionImageUrl\":\"https://example.invalid/" + strings.Repeat("a", 2048) + "\",\"ReactionSpriteImageUrl\":null,\"ReactionType\":\"FutureReaction\"}"),
			},

			{
				Name:     "reaction-final-newline",
				Kind:     "reaction",
				URI:      "https://example.invalid/image.png\n",
				Rejected: false,
				Wire:     json.RawMessage("{\"BrandedDisplayName\":null,\"Id\":\"fixture-reaction\",\"Identity\":null,\"ReactionImageUrl\":\"https://example.invalid/image.png\\n\",\"ReactionSpriteImageUrl\":null,\"ReactionType\":\"FutureReaction\"}"),
			},

			{
				Name:     "reaction-interior-newline",
				Kind:     "reaction",
				URI:      "https://example.invalid/image\n.png",
				Rejected: true,
			},

			{
				Name:     "theme-open-fields",
				Kind:     "theme",
				Rejected: false,
				Wire:     json.RawMessage("{\"BackgroundImageDarkPreAuthUri\":null,\"BackgroundImageDarkUri\":null,\"BackgroundImageLightPreAuthUri\":null,\"BackgroundImageLightUri\":null,\"BrandAccentColor\":\"future-color\",\"ChatBackgroundImageAlignment\":\"FutureAlignment\",\"ChatBackgroundImageDarkUri\":null,\"ChatBackgroundImageLightUri\":null,\"DisableOriginalReactions\":false,\"DisplayName\":null,\"EnableChatBackground\":false,\"Enabled\":false,\"Identity\":\"fixture-theme\",\"LogoImageDarkPreAuthUri\":null,\"LogoImageDarkUri\":null,\"LogoImageLightPreAuthUri\":null,\"LogoImageLightUri\":\"relative-or-future\",\"MeetingInviteLogoImageDarkPreAuthUri\":null,\"MeetingInviteLogoImageLightPreAuthUri\":null,\"MeetingReactions\":[]}"),
			},
		},
	}

	for _, f := range fixture.Cases {

		for _, mode := range []auth.Mode{auth.Application, auth.Delegated} {
			c := testutil.Case{Name: f.Name + "-" + string(mode), Mode: mode, Want: testutil.Expected{JSON: f.Wire}, Invoke: func(context.Context, *msteams.Client) testutil.Observation {
				switch f.Kind {
				case "image":
					v, e := resource.NewBackgroundImage("fixture-image", -1, "Fixture", f.URI, resource.BackgroundImageOptions{})
					return testutil.Observation{Value: v, Err: e}
				case "slate":
					v, e := resource.NewAssuranceSlate("fixture-slate", "Fixture", f.URI, resource.AssuranceSlateOptions{})
					return testutil.Observation{Value: v, Err: e}
				case "reaction":
					v, e := resource.NewReaction("fixture-reaction", f.URI, "FutureReaction", resource.ReactionOptions{})
					return testutil.Observation{Value: v, Err: e}
				default:
					logo, color, alignment, no := "relative-or-future", "future-color", "FutureAlignment", false
					v, e := resource.NewBrandingTheme("fixture-theme", resource.ThemeOptions{ThemeFields: resource.ThemeFields{LogoImageLightURI: &logo, BrandAccentColor: &color, ChatBackgroundImageAlignment: &alignment, EnableChatBackground: &no, Enabled: &no, DisableOriginalReactions: &no}})
					return testutil.Observation{Value: v, Err: e}
				}
			}}
			if f.Rejected {
				c.Want.JSON, c.Want.Error = nil, resource.ErrInput
			}
			run(t, c)
		}
	}
}

func TestUnitBrandingAssetsOwnPointersAndProjectKnownFields(t *testing.T) {
	t.Parallel()
	no, future := false, "FutureAlignment"
	theme, err := resource.NewBrandingTheme("fixture-theme", resource.ThemeOptions{ThemeFields: resource.ThemeFields{Enabled: &no, ChatBackgroundImageAlignment: &future}})
	if err != nil {
		t.Fatal(err)
	}
	no, future = true, "changed"
	if theme.Enabled == nil || *theme.Enabled || *theme.ChatBackgroundImageAlignment != "FutureAlignment" {
		t.Fatal("local builder retained mutable option pointers")
	}
	theme.RawFields = map[string]json.RawMessage{"Future": json.RawMessage("true")}
	list, err := resource.Assets(theme)
	if err != nil {
		t.Fatal(err)
	}
	*theme.Enabled = true
	raw, err := json.Marshal(list)
	var projected []map[string]json.RawMessage
	if err != nil || json.Unmarshal(raw, &projected) != nil || string(projected[0]["Enabled"]) != "false" || projected[0]["Future"] != nil || string(projected[0]["MeetingReactions"]) != "[]" {
		t.Fatal("request ownership or known nested projection changed")
	}
}
