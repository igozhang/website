package main

import (
	"testing"
	"time"
)

func TestParseOpsConfig_IgnoresDeprecatedReloadInterval(t *testing.T) {
	const legacy = `
[global]
reload_interval = 30s
maintenance_interval = 2h
`
	s, err := parseOpsConfig(legacy)
	if err != nil {
		t.Fatal(err)
	}
	if s.maintenanceInterval != 2*time.Hour {
		t.Fatalf("maintenance=%v", s.maintenanceInterval)
	}
}

func TestParseOpsConfigExample(t *testing.T) {
	s, err := parseOpsConfig(string(opsConfigExample))
	if err != nil {
		t.Fatal(err)
	}
	if s.maxStashBytes != 200*1024 {
		t.Fatalf("maxStashBytes=%d", s.maxStashBytes)
	}
	if s.zhijianFuseMs != 4000 {
		t.Fatalf("fuseMs=%d", s.zhijianFuseMs)
	}
	if s.transferDirMaxBytes != 9*1024*1024*1024 {
		t.Fatalf("dir max=%d", s.transferDirMaxBytes)
	}
	if s.maintenanceInterval != time.Hour {
		t.Fatalf("maintenance=%v", s.maintenanceInterval)
	}
	if len(s.footerLinks) != 1 || s.footerLinks[0].Href != "https://igozhang.cn" {
		t.Fatalf("footer=%+v", s.footerLinks)
	}
	if s.siteTitle != defaultSiteDisplayName {
		t.Fatalf("site title=%q", s.siteTitle)
	}
}

func TestParseOpsConfig_FooterTextOnlyLinks(t *testing.T) {
	s, err := parseOpsConfig(`[footer]
max_links = 6
link = igozhang.cn
link = only text |
link = with url | https://example.com
link = | https://empty-text.example
link = bad | javascript:alert(1)
`)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.footerLinks) != 4 {
		t.Fatalf("want 4 links, got %+v", s.footerLinks)
	}
	if s.footerLinks[0].Text != "igozhang.cn" || s.footerLinks[0].Href != "" {
		t.Fatalf("text-only: %+v", s.footerLinks[0])
	}
	if s.footerLinks[1].Text != "only text" || s.footerLinks[1].Href != "" {
		t.Fatalf("empty href: %+v", s.footerLinks[1])
	}
	if s.footerLinks[2].Text != "with url" || s.footerLinks[2].Href != "https://example.com" {
		t.Fatalf("with url: %+v", s.footerLinks[2])
	}
	if s.footerLinks[3].Text != "bad" || s.footerLinks[3].Href != "" {
		t.Fatalf("unsafe href demote: %+v", s.footerLinks[3])
	}
}

func TestParseFooterLinkValue(t *testing.T) {
	cases := []struct {
		in, text, href string
	}{
		{"igozhang.cn", "igozhang.cn", ""},
		{"igozhang.cn |", "igozhang.cn", ""},
		{"igozhang.cn | https://igozhang.cn", "igozhang.cn", "https://igozhang.cn"},
		{"  a  |  /fs  ", "a", "/fs"},
		{"| https://x.com", "", "https://x.com"},
	}
	for _, c := range cases {
		text, href := parseFooterLinkValue(c.in)
		if text != c.text || href != c.href {
			t.Fatalf("%q => (%q,%q), want (%q,%q)", c.in, text, href, c.text, c.href)
		}
	}
}

func TestParseOpsConfig_BeijingOffsetHours(t *testing.T) {
	s, err := parseOpsConfig("[site]\nbeijing_offset_hours = -1\n")
	if err != nil {
		t.Fatal(err)
	}
	if s.beijingOffsetHours != -1 {
		t.Fatalf("offset=%d", s.beijingOffsetHours)
	}
	if _, err := parseOpsConfig("[site]\nbeijing_offset_hours = 13\n"); err == nil {
		t.Fatal("expected error for 13")
	}
}

func TestParseOpsConfig_SiteTitle(t *testing.T) {
	s, err := parseOpsConfig("[site]\ntitle = igozhang Custom line\n")
	if err != nil {
		t.Fatal(err)
	}
	if s.siteTitle != "igozhang" || s.siteTagline != "Custom line" {
		t.Fatalf("title=%q tagline=%q", s.siteTitle, s.siteTagline)
	}
	s2, err := parseOpsConfig("[site]\ntitle = igozhang\n")
	if err != nil {
		t.Fatal(err)
	}
	if s2.siteTitle != "igozhang" || s2.siteTagline != defaultSiteTagline {
		t.Fatalf("default tagline: title=%q tagline=%q", s2.siteTitle, s2.siteTagline)
	}
	if siteTagline() != defaultSiteTagline {
		t.Fatalf("siteTagline()=%q", siteTagline())
	}
}

func TestParseOpsConfig_IgokeyEnabled(t *testing.T) {
	s, err := parseOpsConfig("[igokey]\nenabled = off\n")
	if err != nil {
		t.Fatal(err)
	}
	if s.igokeyEnabled {
		t.Fatal("expected igokey off")
	}
	s2, err := parseOpsConfig(string(opsConfigExample))
	if err != nil || !s2.igokeyEnabled {
		t.Fatalf("example igokey=%v err=%v", s2.igokeyEnabled, err)
	}
}
