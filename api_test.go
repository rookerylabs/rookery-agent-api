package api

import "testing"

func TestValidAction(t *testing.T) {
	valid := []string{ActionStart, ActionStop, ActionRestart, ActionEnable, ActionDisable}
	for _, a := range valid {
		if !ValidAction(a) {
			t.Errorf("ValidAction(%q) = false, want true", a)
		}
	}
	invalid := []string{"", "reload", "mask", "START", "start ", "--help", "start\nstop"}
	for _, a := range invalid {
		if ValidAction(a) {
			t.Errorf("ValidAction(%q) = true, want false", a)
		}
	}
}

func TestUnitURLBuilders(t *testing.T) {
	cases := []struct {
		name     string
		file     string
		validate string
		logs     string
	}{
		{
			name:     "ntfy.container",
			file:     "/v1/units/ntfy.container/file",
			validate: "/v1/units/ntfy.container/validate",
			logs:     "/v1/units/ntfy.container/logs",
		},
		{
			name:     "app@1.container",
			file:     "/v1/units/app@1.container/file",
			validate: "/v1/units/app@1.container/validate",
			logs:     "/v1/units/app@1.container/logs",
		},
		{
			name:     "a?b=1#frag/sub.container",
			file:     "/v1/units/a%3Fb=1%23frag%2Fsub.container/file",
			validate: "/v1/units/a%3Fb=1%23frag%2Fsub.container/validate",
			logs:     "/v1/units/a%3Fb=1%23frag%2Fsub.container/logs",
		},
		{
			name:     "../etc/passwd",
			file:     "/v1/units/..%2Fetc%2Fpasswd/file",
			validate: "/v1/units/..%2Fetc%2Fpasswd/validate",
			logs:     "/v1/units/..%2Fetc%2Fpasswd/logs",
		},
	}

	for _, c := range cases {
		if got := UnitFileURL(c.name); got != c.file {
			t.Errorf("UnitFileURL(%q) = %q, want %q", c.name, got, c.file)
		}
		if got := UnitValidateURL(c.name); got != c.validate {
			t.Errorf("UnitValidateURL(%q) = %q, want %q", c.name, got, c.validate)
		}
		if got := UnitLogsURL(c.name); got != c.logs {
			t.Errorf("UnitLogsURL(%q) = %q, want %q", c.name, got, c.logs)
		}
		wantUpdate := c.file[:len(c.file)-len(SubFile)] + SubUpdate
		if got := UnitUpdateURL(c.name); got != wantUpdate {
			t.Errorf("UnitUpdateURL(%q) = %q, want %q", c.name, got, wantUpdate)
		}
	}
}

func TestWireConstants(t *testing.T) {
	if Version != "1" {
		t.Errorf("Version = %q, want 1", Version)
	}
	if SystemScopeID != "system" {
		t.Errorf("SystemScopeID = %q, want system", SystemScopeID)
	}
	if HeaderAuth != "Authorization" {
		t.Errorf("HeaderAuth = %q, want Authorization", HeaderAuth)
	}

	params := map[string]string{
		"ScopeParam": ScopeParam,
		"KindParam":  KindParam,
		"NameParam":  NameParam,
		"LinesParam": LinesParam,
		"SinceParam": SinceParam,
		"AllParam":   AllParam,
	}
	wantParams := map[string]string{
		"ScopeParam": "scope",
		"KindParam":  "kind",
		"NameParam":  "name",
		"LinesParam": "lines",
		"SinceParam": "since",
		"AllParam":   "all",
	}
	for k, want := range wantParams {
		if got := params[k]; got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}

	paths := map[string]string{
		"PathHealth":           PathHealth,
		"PathScopes":           PathScopes,
		"PathUnits":            PathUnits,
		"PathContainers":       PathContainers,
		"PathStats":            PathStats,
		"PathResources":        PathResources,
		"SubInspect":           SubInspect,
		"PathResourcesInspect": PathResourcesInspect,
		"PathMetrics":          PathMetrics,
		"PathGPUs":             PathGPUs,
		"PathDaemonReload":     PathDaemonReload,
		"PathImagesPrune":      PathImagesPrune,
		"PathSecrets":          PathSecrets,
		"PathUnitsPrefix":      PathUnitsPrefix,
		"SubFile":              SubFile,
		"SubLogs":              SubLogs,
		"SubValidate":          SubValidate,
		"SubUpdate":            SubUpdate,
	}
	wantPaths := map[string]string{
		"PathHealth":           "/v1/healthz",
		"PathScopes":           "/v1/scopes",
		"PathUnits":            "/v1/units",
		"PathContainers":       "/v1/containers",
		"PathStats":            "/v1/stats",
		"PathResources":        "/v1/resources",
		"SubInspect":           "/inspect",
		"PathResourcesInspect": "/v1/resources/inspect",
		"PathMetrics":          "/v1/metrics",
		"PathGPUs":             "/v1/gpus",
		"PathDaemonReload":     "/v1/daemon-reload",
		"PathImagesPrune":      "/v1/images/prune",
		"PathSecrets":          "/v1/secrets",
		"PathUnitsPrefix":      "/v1/units/",
		"SubFile":              "/file",
		"SubLogs":              "/logs",
		"SubValidate":          "/validate",
		"SubUpdate":            "/update",
	}
	for k, want := range wantPaths {
		if got := paths[k]; got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
}
