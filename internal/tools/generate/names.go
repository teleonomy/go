package main

import (
	"fmt"
	"strings"
	"unicode"
)

// services gives each service of the contract its field of Client. A new
// service needs a name here before it can be generated.
var services = map[string]string{
	"Functions": "Functions", "Skill": "Skills", "AgentConfig": "AgentConfig",
	"Auth": "Auth", "Billing": "Billing", "Credential": "Credentials", "EnvironmentVariable": "EnvironmentVariables",
	"Identity": "Identities", "ManagedIdentity": "Identities", "Machine": "Machines", "NetworkPolicy": "NetworkPolicy",
	"Organization": "Organizations", "Project": "Projects", "Provider": "Providers", "Session": "Sessions",
	"SshKey": "SSHKeys", "Token": "Tokens", "Usage": "Usage", "Volume": "Volumes",
}

// methodNames holds the method names that methodName cannot derive.
var methodNames = map[string]string{
	"CreateFunction": "Create", "GetFunction": "Get", "UpdateFunction": "Update", "DeleteFunction": "Delete",
	"CallFunction": "Call", "InvokeFunction": "Invoke",
	"GetIdentity": "Get", "CreateManagedIdentity": "CreateManaged", "DeleteManagedIdentity": "DeleteManaged",
}

// typeNames renames schemas whose short name is taken by another package.
var typeNames = map[string]string{
	"teleonomy.identities.v1.Identity": "AccessIdentity",
}

// handwritten lists the package's exported names outside generated files.
var handwritten = []string{
	"Client", "Config", "NewClient", "Error", "Nullable", "NewNullable", "Null", "Double", "Duration", "NewDuration",
}

var standardActions = []string{
	"Get", "List", "Create", "Update", "Delete", "Start", "Stop", "Wake", "Suspend", "Expunge", "Undelete", "Revoke",
}

// methodName drops the resource from an RPC name that its service implies.
func methodName(service, group, rpc string) string {
	if name, ok := methodNames[rpc]; ok {
		return name
	}
	for _, action := range standardActions {
		if rpc == action+service {
			return action
		}
	}
	if resource, ok := strings.CutPrefix(rpc, "List"); ok && goName(resource) == group {
		return "List"
	}
	return goName(rpc)
}

var initialisms = map[string]string{
	"api": "API", "apis": "APIs", "cidrs": "CIDRs", "cpu": "CPU", "cpus": "CPUs", "dns": "DNS", "hmac": "HMAC",
	"http": "HTTP", "id": "ID", "ids": "IDs", "ip": "IP", "mcp": "MCP", "mib": "MiB", "oauth": "OAuth", "pid": "PID",
	"sha1": "SHA1", "sha256": "SHA256", "ssh": "SSH", "tcp": "TCP", "ttl": "TTL", "uri": "URI", "url": "URL",
}

// words splits a camel-case or upper snake-case name into lowercase words.
func words(name string) []string {
	if name == strings.ToUpper(name) {
		return strings.FieldsFunc(strings.ToLower(name), func(r rune) bool { return r == '_' })
	}
	var list []string
	start := 0
	for i, r := range name {
		if i > start && unicode.IsUpper(r) {
			list = append(list, strings.ToLower(name[start:i]))
			start = i
		}
	}
	return append(list, strings.ToLower(name[start:]))
}

// goName returns the exported Go form of a contract name.
func goName(name string) string {
	var b strings.Builder
	for _, word := range words(name) {
		if known, ok := initialisms[word]; ok {
			b.WriteString(known)
		} else {
			b.WriteString(strings.ToUpper(word[:1]) + word[1:])
		}
	}
	return b.String()
}

// argName returns the Go form of a path parameter.
func argName(name string) string {
	list := words(name)
	return list[0] + strings.TrimPrefix(goName(name), goName(list[0]))
}

// typeName returns the Go type of a schema. A nested message carries its
// parent's name: teleonomy.compute.v1.Machine.State is MachineState.
func typeName(schemaName string) (string, error) {
	if name, ok := typeNames[schemaName]; ok {
		return name, nil
	}
	_, short, ok := strings.Cut(schemaName, ".v1.")
	if !ok {
		parts := strings.Split(schemaName, ".")
		if parts[0] != "google" {
			return "", fmt.Errorf("choose a type name for schema %s", schemaName)
		}
		short = parts[len(parts)-1]
	}
	var b strings.Builder
	for part := range strings.SplitSeq(short, ".") {
		b.WriteString(goName(part))
	}
	return b.String(), nil
}

// enumPrefix returns the prefix that a schema's enum values share, such as
// TUNNEL_KIND_ for TunnelKind.
func enumPrefix(schemaName string) string {
	last := schemaName[strings.LastIndex(schemaName, ".")+1:]
	return strings.ToUpper(strings.Join(words(last), "_")) + "_"
}
