package titleimage

import (
	"errors"
	"strings"
	"testing"
)

func TestGenerateSVG_GeneratesAllTemplates(t *testing.T) {
	for _, tmpl := range ListTemplates() {
		svg, err := GenerateSVG(GenerateInput{
			Title:    "ブログタイトル画像ジェネレータ",
			Template: tmpl.ID,
		})
		if err != nil {
			t.Fatalf("GenerateSVG(%s): %v", tmpl.ID, err)
		}
		for _, want := range []string{`<svg xmlns="http://www.w3.org/2000/svg"`, `viewBox="0 0 1200 675"`, `</svg>`} {
			if !strings.Contains(svg, want) {
				t.Fatalf("svg for %s missing %q:\n%s", tmpl.ID, want, svg)
			}
		}
	}
}

func TestGenerateSVG_EscapesTitle(t *testing.T) {
	svg, err := GenerateSVG(GenerateInput{
		Title:    `<script>&"'</script>`,
		Template: TemplateDiary,
	})
	if err != nil {
		t.Fatalf("GenerateSVG: %v", err)
	}
	for _, want := range []string{`&lt;script&gt;`, `&amp;`, `&#34;`, `&#39;`} {
		if !strings.Contains(svg, want) {
			t.Fatalf("escaped svg missing %q:\n%s", want, svg)
		}
	}
	if strings.Contains(svg, `<script>`) || strings.Contains(svg, `"</script>`) {
		t.Fatalf("svg contains unescaped title:\n%s", svg)
	}
}

func TestGenerateSVG_RendersCategoryBesideIcon(t *testing.T) {
	svg, err := GenerateSVG(GenerateInput{
		Title:    "title",
		Category: "Tech",
		Template: TemplateTech,
	})
	if err != nil {
		t.Fatalf("GenerateSVG: %v", err)
	}
	for _, want := range []string{`<text x="178" y="96"`, `dominant-baseline="middle"`, `>Tech</text>`} {
		if !strings.Contains(svg, want) {
			t.Fatalf("category svg missing %q:\n%s", want, svg)
		}
	}
}

func TestGenerateSVG_EscapesCategory(t *testing.T) {
	svg, err := GenerateSVG(GenerateInput{
		Title:    "title",
		Category: `<script>&"'</script>`,
		Template: TemplateDiary,
	})
	if err != nil {
		t.Fatalf("GenerateSVG: %v", err)
	}
	for _, want := range []string{`&lt;script&gt;`, `&amp;`, `&#34;`, `&#39;`} {
		if !strings.Contains(svg, want) {
			t.Fatalf("escaped svg missing %q:\n%s", want, svg)
		}
	}
	if strings.Contains(svg, `<script>`) || strings.Contains(svg, `"</script>`) {
		t.Fatalf("svg contains unescaped category:\n%s", svg)
	}
}

func TestGenerateSVG_InvalidTemplate(t *testing.T) {
	_, err := GenerateSVG(GenerateInput{
		Title:    "title",
		Template: TemplateID("unknown"),
	})
	if !errors.Is(err, ErrInvalidTemplate) {
		t.Fatalf("err = %v, want ErrInvalidTemplate", err)
	}
}

func TestGenerateSVG_DefaultsToDiary(t *testing.T) {
	svg, err := GenerateSVG(GenerateInput{Title: "title"})
	if err != nil {
		t.Fatalf("GenerateSVG: %v", err)
	}
	if !strings.Contains(svg, `id="diary-bg"`) {
		t.Fatalf("default template should be diary:\n%s", svg)
	}
}

func TestGenerateSVG_SampleTitleUsesSameFontSize(t *testing.T) {
	for _, tmpl := range ListTemplates() {
		svg, err := GenerateSVG(GenerateInput{
			Title:    "ブログタイトル画像ジェネレータ",
			Template: tmpl.ID,
		})
		if err != nil {
			t.Fatalf("GenerateSVG(%s): %v", tmpl.ID, err)
		}
		if !strings.Contains(svg, `font-weight="700" font-size="84"`) {
			t.Fatalf("title font size for %s should be 84px:\n%s", tmpl.ID, svg)
		}
	}
}

func TestGenerateSVG_LongTitleUses48pxFontSize(t *testing.T) {
	svg, err := GenerateSVG(GenerateInput{
		Title:    "あいうえおかきくけこさしすせそたちつてとなにぬねのはひふへ",
		Template: TemplateDiary,
	})
	if err != nil {
		t.Fatalf("GenerateSVG: %v", err)
	}
	if !strings.Contains(svg, `font-weight="700" font-size="48"`) {
		t.Fatalf("long title font size should be 48px:\n%s", svg)
	}
}

func TestGenerateSVG_28RuneTitleKeepsDefaultFontSize(t *testing.T) {
	svg, err := GenerateSVG(GenerateInput{
		Title:    "あいうえおかきくけこさしすせそたちつてとなにぬねのはひふ",
		Template: TemplateDiary,
	})
	if err != nil {
		t.Fatalf("GenerateSVG: %v", err)
	}
	if !strings.Contains(svg, `font-weight="700" font-size="84"`) {
		t.Fatalf("28 rune title font size should stay 84px:\n%s", svg)
	}
}

func TestGenerateSVG_TitleIsCenteredHorizontally(t *testing.T) {
	for _, tmpl := range ListTemplates() {
		svg, err := GenerateSVG(GenerateInput{
			Title:    "ブログタイトル画像ジェネレータ",
			Template: tmpl.ID,
		})
		if err != nil {
			t.Fatalf("GenerateSVG(%s): %v", tmpl.ID, err)
		}
		for _, want := range []string{`text-anchor="middle"`, `<text x="600"`} {
			if !strings.Contains(svg, want) {
				t.Fatalf("title for %s should be horizontally centered with %q:\n%s", tmpl.ID, want, svg)
			}
		}
	}
}

func TestGenerateSVG_StyledTitleWithExplicitBreak(t *testing.T) {
	svg, err := GenerateSVG(GenerateInput{Title: `**太字** *斜体*|[ブランド色]{color=brand}\|末尾`})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`font-weight="700">太字</tspan>`,
		`font-style="italic">斜体</tspan></text><text `,
		`fill="#d97706">ブランド色</tspan>`,
		`>|末尾</tspan>`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG is missing %q", want)
		}
	}
}

func TestGenerateSVG_BookTitleLineSpacingFollowsFontSize(t *testing.T) {
	for _, tc := range []struct {
		title string
		lines []string
	}{
		{
			title: "読書|日記|三月",
			lines: []string{`y="231">読書</text>`, `y="330">日記</text>`, `y="429">三月</text>`},
		},
		{
			title: "あいうえおかきくけこ|さしすせそたちつてと|なにぬねのはひふへほ",
			lines: []string{`y="273">あいうえおかきくけこ</text>`, `y="330">さしすせそたちつてと</text>`, `y="387">なにぬねのはひふへほ</text>`},
		},
	} {
		svg, err := GenerateSVG(GenerateInput{Title: tc.title, Template: TemplateBook})
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range tc.lines {
			if !strings.Contains(svg, line) {
				t.Errorf("Book SVG is missing %q", line)
			}
		}
	}
}
