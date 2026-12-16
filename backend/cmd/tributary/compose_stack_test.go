package main

import (
	"os"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestCompose_webService(t *testing.T) {
	data, err := os.ReadFile("../../../docker/compose/compose.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		t.Fatal(err)
	}
	services := mapValue(t, docMap(t, &root), "services")
	for _, name := range []string{"db", "tributary", "web"} {
		if mapGet(services, name) == nil {
			t.Fatalf("missing service %s", name)
		}
	}
	web := mapGet(services, "web")
	ports := seqValues(t, mapGet(web, "ports"))
	if !contains(ports, "127.0.0.1:5173:5173") {
		t.Fatalf("web ports = %#v", ports)
	}
	for _, port := range ports {
		if strings.Contains(port, "8080") {
			t.Fatalf("web publishes %s", port)
		}
	}
	if !nodeContains(mapGet(web, "depends_on"), "tributary") {
		t.Fatal("web does not depend on tributary")
	}
	apiPorts := seqValues(t, mapGet(mapGet(services, "tributary"), "ports"))
	if !contains(apiPorts, "127.0.0.1:8080:8080") {
		t.Fatalf("tributary ports = %#v", apiPorts)
	}
	if mapGet(mapGet(services, "tributary"), "command") != nil {
		t.Fatal("tributary command should be unset; the image starts the API")
	}
	origin := "TRIBUTARY_API_ORIGIN"
	webEnv := mapGet(web, "environment")
	if got := mapGet(webEnv, origin); got == nil || got.Value != "http://tributary:8080" {
		t.Fatalf("web %s = %#v", origin, got)
	}
	for _, name := range []string{"db", "tributary"} {
		if mapGet(mapGet(mapGet(services, name), "environment"), origin) != nil {
			t.Fatalf("%s sets %s", name, origin)
		}
	}
}

func TestCompose_authSeedDisablesSignUp(t *testing.T) {
	data, err := os.ReadFile("../../../docker/auth/seed.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		t.Fatal(err)
	}
	var conns *yaml.Node
	var walk func(*yaml.Node)
	walk = func(n *yaml.Node) {
		if n == nil {
			return
		}
		if n.Kind == yaml.MappingNode {
			if k := mapGet(n, "connections"); k != nil && k.Kind == yaml.SequenceNode {
				conns = k
			}
		}
		for _, c := range n.Content {
			walk(c)
		}
	}
	walk(&root)
	if conns == nil {
		t.Fatal("seed has no connections block")
	}
	for _, item := range conns.Content {
		if mapGet(item, "name") != nil && mapGet(item, "name").Value == "Username-Password-Authentication" {
			if v := mapGet(item, "disable_signup"); v == nil || v.Value != "true" {
				t.Fatalf("Username-Password-Authentication disable_signup = %v, want true", v)
			}
			opts := mapGet(item, "password_options")
			complexity := mapGet(opts, "complexity")
			if v := mapGet(complexity, "min_length"); v == nil || v.Value != "12" {
				t.Fatalf("Username-Password-Authentication password_options.complexity.min_length = %v, want 12", v)
			}
			return
		}
	}
	t.Fatal("seed has no Username-Password-Authentication connection")
}

func docMap(t *testing.T, root *yaml.Node) *yaml.Node {
	t.Helper()
	if root.Kind == yaml.DocumentNode && len(root.Content) == 1 {
		root = root.Content[0]
	}
	if root.Kind != yaml.MappingNode {
		t.Fatalf("compose root kind %d", root.Kind)
	}
	return root
}

func mapGet(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func mapValue(t *testing.T, m *yaml.Node, key string) *yaml.Node {
	t.Helper()
	v := mapGet(m, key)
	if v == nil {
		t.Fatalf("missing %s", key)
	}
	return v
}

func seqValues(t *testing.T, n *yaml.Node) []string {
	t.Helper()
	if n == nil || n.Kind != yaml.SequenceNode {
		t.Fatalf("want sequence, got %#v", n)
	}
	out := make([]string, 0, len(n.Content))
	for _, item := range n.Content {
		out = append(out, item.Value)
	}
	return out
}

func contains(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

func nodeContains(n *yaml.Node, want string) bool {
	if n == nil {
		return false
	}
	if n.Kind == yaml.ScalarNode {
		return n.Value == want
	}
	for _, child := range n.Content {
		if nodeContains(child, want) {
			return true
		}
	}
	return false
}
