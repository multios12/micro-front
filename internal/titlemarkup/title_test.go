package titlemarkup

import "testing"

func TestTitleMarkup(t *testing.T) {
	source := `**太字** *斜体* [赤]{color=red}|続き\|末尾`
	if got, want := Plain(source), "太字 斜体 赤続き|末尾"; got != want {
		t.Errorf("Plain() = %q, want %q", got, want)
	}
	want := `<strong>太字</strong> <em>斜体</em> <span style="color:red">赤</span>続き|末尾`
	if got := string(HTML(source)); got != want {
		t.Errorf("HTML() = %q, want %q", got, want)
	}
}

func TestHTMLEscapesTitleTextAndRejectsInvalidColor(t *testing.T) {
	source := `**<script>** [赤]{color=red;display:none}`
	want := `<strong>&lt;script&gt;</strong> [赤]{color=red;display:none}`
	if got := string(HTML(source)); got != want {
		t.Errorf("HTML() = %q, want %q", got, want)
	}
}

func TestHTMLResolvesBrandColor(t *testing.T) {
	if got, want := string(HTML(`[文字]{color=brand}`)), `<span style="color:#d97706">文字</span>`; got != want {
		t.Errorf("HTML() = %q, want %q", got, want)
	}
}
