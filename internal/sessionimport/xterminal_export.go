package sessionimport

import (
	"errors"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ErrXterminalTextTooLarge lets the paste form explain the size limit without
// including any part of the submitted text.
var ErrXterminalTextTooLarge = errors.New("Xterminal SSH text exceeds the session import size limit")

// ParseXterminalText parses what the user pasted from the SSH list. It does
// not access the system clipboard, the filesystem or the Xterminal repository.
// Format: https://docs.xterminal.cn/connections/import-export
func ParseXterminalText(text string) (Result, error) {
	return parseXterminalText(text, "Xterminal")
}

func parseXterminalExport(path string) (Result, error) {
	data, err := readFileBytes(path)
	if err != nil {
		return Result{}, err
	}
	return parseXterminalText(string(data), filepath.Base(path))
}

func parseXterminalText(text, source string) (Result, error) {
	if len(text) > MaxFileSize {
		return Result{}, ErrXterminalTextTooLarge
	}
	if !utf8.ValidString(text) || strings.IndexByte(text, 0) >= 0 {
		return Result{}, errors.New("expected an Xterminal SSH export in UTF-8 plain text")
	}
	var result Result
	lineNumber, records := 0, 0
	for line := range strings.SplitSeq(strings.TrimPrefix(text, bom), "\n") {
		lineNumber++
		line = strings.Trim(line, " \t\r")
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		if records == MaxEntries {
			result.warn("%s: more than %d records; the rest were not read", source, MaxEntries)
			break
		}
		records++
		fields, ok := xterminalExportFields(line)
		if !ok {
			// Never quote the bad token or line: either may contain a password.
			result.warn("%s: invalid key=value record on line %d; skipped", source, lineNumber)
			continue
		}
		protocol := strings.ToLower(fields["protocol"])
		// The user chose the SSH importer. A missing protocol means SSH, but
		// an explicitly different protocol or an unresolved route is not SSH we can import.
		if (protocol != "" && protocol != "ssh") || xterminalHasRoute(fields) {
			result.Skipped++
			continue
		}
		host, user := fields["host"], fields["user"]
		if host == "" || host != clean(host, 255) || strings.ContainsAny(host, "@ /\\\t") || user != clean(user, 128) {
			result.warn("%s: invalid SSH destination on line %d; skipped", source, lineNumber)
			continue
		}
		port := defaultPort
		if p := fields["port"]; p != "" {
			n, err := strconv.ParseUint(p, 10, 16)
			if err != nil || n == 0 {
				result.warn("%s: invalid port on line %d; skipped", source, lineNumber)
				continue
			}
			port = int(n)
		}
		entry := Entry{Protocol: SSH, Name: fields["title"], Host: host, Port: port, User: user, Source: source}
		if id := fields["groupid"]; id != "" && id != "null" && id != "undefined" && len(id) <= maxGroupLength && id == clean(id, maxGroupLength) {
			entry.XterminalGroupID = id
		}
		auth := strings.ToLower(fields["authtype"])
		if auth == "" {
			auth = "password"
		}
		if auth == "password" && fields["privatekey"] == "" && fields["identityid"] == "" {
			entry.Password = fields["password"]
		}
		before := len(result.Entries)
		result.add(entry)
		if len(result.Entries) > before {
			if auth == "privatekey" {
				result.Keys++
			}
			if fields["password"] != "" || fields["passphrase"] != "" {
				result.PlainSecrets++
			}
		}
	}
	if len(result.Entries) == 0 {
		return result, errors.New("no importable SSH connections; choose text copied from Xterminal's SSH list")
	}
	return result, nil
}

// A route ID is local to Xterminal. In particular, don't attach a password
// for a host reached through a jump server to a new direct connection.
func xterminalHasRoute(fields map[string]string) bool {
	for key, value := range fields {
		if strings.HasPrefix(key, "jump") || strings.HasPrefix(key, "proxy") {
			switch value {
			case "", "[]", "null", "false":
			default:
				return true
			}
		}
	}
	return false
}

// xterminalExportFields splits space-separated key=value pairs, not shell
// words. Spaces inside quotes and literal '=', '$' and '#' in a password are
// data. Only the quote delimiter and backslash are unescaped inside quotes.
func xterminalExportFields(line string) (map[string]string, bool) {
	fields := make(map[string]string)
	for line != "" {
		i := strings.IndexAny(line, "= \t")
		if i < 1 || line[i] != '=' || len(fields) >= 128 {
			return nil, false
		}
		key := strings.ToLower(line[:i])
		switch key {
		case "auth":
			key = "authtype"
		case "username":
			key = "user"
		case "pass":
			key = "password"
		}
		if _, duplicate := fields[key]; duplicate {
			return nil, false
		}
		line = line[i+1:]
		if len(line) > 0 && (line[0] == '"' || line[0] == '\'') {
			quote := line[0]
			var value strings.Builder
			i = 1
			for ; i < len(line) && line[i] != quote; i++ {
				if line[i] == '\\' && i+1 < len(line) && (line[i+1] == quote || line[i+1] == '\\') {
					i++
				}
				value.WriteByte(line[i])
			}
			if i == len(line) || (i+1 < len(line) && line[i+1] != ' ' && line[i+1] != '\t') {
				return nil, false
			}
			fields[key], line = value.String(), line[i+1:]
		} else {
			i = strings.IndexAny(line, " \t")
			if i == -1 {
				i = len(line)
			}
			// A retained hostname must not keep the whole plaintext file alive.
			fields[key], line = strings.Clone(line[:i]), line[i:]
		}
		line = strings.TrimLeft(line, " \t")
	}
	return fields, true
}
