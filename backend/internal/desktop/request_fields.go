package desktop

import (
	"regexp"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

var pathToken = regexp.MustCompile(`\{([^{}]+)\}`)

func (c *composer) syncURL() error {
	address, params, err := splitQuery(strings.TrimSpace(c.URL), c.Params)
	if err != nil {
		return err
	}
	c.URL = address
	c.Params = params
	c.PathParams = syncPathParams(address, c.PathParams)
	return nil
}

func syncPathParams(address string, existing []pair) []pair {
	path, _, _ := strings.Cut(address, "#")
	path, _, _ = strings.Cut(path, "?")
	if _, rest, ok := strings.Cut(path, "://"); ok {
		_, path, _ = strings.Cut(rest, "/")
	} else if strings.HasPrefix(path, "//") {
		_, path, _ = strings.Cut(path[2:], "/")
	}
	path = variable.ReplaceAllString(path, "")
	prior := map[string]pair{}
	for _, p := range existing {
		prior[strings.TrimSpace(p.Key)] = p
	}
	names := []pair{}
	seen := map[string]bool{}
	for _, m := range pathToken.FindAllStringSubmatch(path, -1) {
		key := strings.TrimSpace(m[1])
		if seen[key] || key == "" {
			continue
		}
		seen[key] = true
		p, ok := prior[key]
		if !ok {
			p = pair{ID: uuid.NewString(), Key: key, Enabled: true}
		}
		names = append(names, p)
	}
	return names
}

func variableDetails(value string, env environment) string {
	vars := map[string]string{}
	for _, item := range env.Variables {
		if item.Enabled && item.Key != "" {
			vars[item.Key] = item.Value
		}
	}
	seen := map[string]bool{}
	var details []string
	for _, match := range variable.FindAllStringSubmatch(value, -1) {
		name := strings.TrimSpace(match[1])
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		if resolved, ok := vars[name]; ok {
			details = append(details, "{{"+name+"}} = "+resolved)
		} else {
			details = append(details, "{{"+name+"}}: "+tr("当前环境未设置"))
		}
	}
	return strings.Join(details, "\n")
}

func withVariableHint(cx *core.Scope, input node, value *string, env environment) node {
	open := core.NewSignal(cx, false)
	details := func() string { return variableDetails(*value, env) }
	return ui.Tooltip{
		Open: func() bool { return open.Get() && details() != "" },
		OnOpenChange: func(next bool, _ base.Reason) {
			if next && details() == "" {
				return
			}
			open.Set(next)
		},
		TextFunc: details,
		Trigger:  input,
	}
}

func (w *workspace) selectedEnvironment() environment {
	if w.active != nil {
		return w.active.env
	}
	envs, active, err := w.environments()
	if err != nil {
		return environment{}
	}
	if i := slices.IndexFunc(envs, func(item environment) bool { return item.ID == active }); i >= 0 {
		return envs[i]
	}
	return environment{}
}

func (w *workspace) requestFile(cx *core.Scope, c *composer, p *pair) {
	multiple := p != nil && p.Multiple
	cx.PickFiles(core.PickFilesOptions{Multiple: multiple}, func(files []core.File, err error) {
		if err != nil {
			w.message.Set(err.Error())
			return
		}
		if len(files) == 0 {
			return
		}
		if p == nil {
			c.BodyFileName = files[0].Name
			c.file = files[0].Path
		} else {
			var paths, names []string
			for _, f := range files {
				paths = append(paths, f.Path)
				names = append(names, f.Name)
			}
			if c.uploads == nil {
				c.uploads = map[string][]string{}
			}
			c.uploads[p.ID] = paths
			p.FileName = strings.Join(names, ", ")
			p.FileContentType = files[0].MIME
		}
		w.redrawDetail()
	})
}
