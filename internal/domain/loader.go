package domain

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ettle/strcase"
)

func parseComment(line string, lineIndex int, queryFilePath string) (queryKind QueryKind, queryName string, queryParamAliases []*QueryParamAlias, ok bool, err error) {
	parts := strings.Split(line, " ")

	// Must have at least query type and name.
	if len(parts) < 2 {
		return "", "", nil, false, nil
	}

	queryKind = QueryKind(parts[0])
	switch queryKind {
	case QueryOne:
	case QueryMany:
	case QueryScalar:
		break
	default:
		return "", "", nil, false, nil
	}

	queryName = strings.TrimSpace(parts[1])

	paramAliases := make(map[string]*QueryParamAlias, 0)
	for _, item := range parts[2:] {
		if item[0] != '$' {
			continue
		}

		itemParts := strings.Split(item, ":")
		if len(itemParts) != 2 {
			return "", "", nil, false, nil
		}

		paramName := itemParts[0][1:]
		goName := itemParts[1]

		if existsParamAlias, ok := paramAliases[goName]; ok && existsParamAlias.ParamName != paramName {
			return "", "", nil, false, fmt.Errorf(`%s:%d:%d: duplicated struct name "%s" with params "%s" and "%s"`, queryFilePath, lineIndex+1, 1, goName, existsParamAlias.ParamName, paramName)
		}

		paramAliases[goName] = &QueryParamAlias{ParamName: paramName, GoName: goName}
	}

	return queryKind, queryName, slices.Collect(maps.Values(paramAliases)), true, nil
}

func parseQueriesFromContent(content []byte, queryFilePath string) ([]*Query, error) {
	queries := make([]*Query, 0)

	waitQuery := false
	var query *Query
	var queryText strings.Builder

	endquery := func() {
		query.Text = queryText.String()
		queryText.Reset()
		queries = append(queries, query)
		waitQuery = false

		fmt.Printf("parsed query: %+v\n", query)
		for _, paramAlias := range query.ParamAliases {
			fmt.Printf("param aliases: %+v\n", *paramAlias)
		}
	}

	for lineIndex, rawLine := range strings.Split(string(content), "\n") {
		line := strings.TrimLeft(rawLine, " ")
		if line == "" {
			continue
		}

		var queryKind QueryKind
		var queryName string
		var paramAliases []*QueryParamAlias
		var commentErr error
		isValidComment := false

		isComment := strings.HasPrefix(line, "--")
		if isComment {
			commentLine := strings.TrimSpace(strings.TrimPrefix(line, "--"))

			queryKind, queryName, paramAliases, isValidComment, commentErr = parseComment(commentLine, lineIndex, queryFilePath)
			if commentErr != nil {
				return nil, commentErr
			}
		}

		if waitQuery && isComment && isValidComment {
			endquery()
		} else if waitQuery && !isComment {
			queryText.WriteString(line)
		}

		if isComment && isValidComment {
			waitQuery = true
			query = &Query{
				Kind:         queryKind,
				Name:         queryName,
				FilePath:     queryFilePath,
				ParamAliases: paramAliases,
				StartLineNum: lineIndex + 2, // lineIndex starts from zero so +1, and we need the next line after the comment so another +1.
			}
		}
	}

	if waitQuery {
		endquery()
	}

	return queries, nil
}

func LoadUserQueries(directory string) ([]*Domain, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, fmt.Errorf(`read dir "%s": %w`, directory, err)
	}

	domains := make(map[string]*Domain, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		entryName := entry.Name()
		if !strings.HasSuffix(entryName, ".dsql") && !strings.HasSuffix(entryName, ".sql") {
			continue
		}

		queryFilePath := filepath.Join(directory, entryName)
		content, err := os.ReadFile(queryFilePath)
		if err != nil {
			return nil, fmt.Errorf(`read file "%s": %w`, queryFilePath, err)
		}

		filename := strings.TrimSuffix(entryName, filepath.Ext(entryName))
		domainName := strcase.ToGoPascal(filename)

		queries, err := parseQueriesFromContent(content, queryFilePath)
		if err != nil {
			return nil, fmt.Errorf("parse queries in %s: %w", queryFilePath, err)
		}

		fmt.Printf("domain name: %s\n", domainName)

		if existDomain, ok := domains[domainName]; ok {
			return nil, fmt.Errorf(`another file "%s" got the same domain name "%s" as current "%s"; rename file to generate unique domain name`, existDomain.OriginalFilename, domainName, queryFilePath)
		}

		domains[domainName] = &Domain{
			Name:             domainName,
			OriginalFilename: queryFilePath,
			Queries:          queries,
		}
	}

	return slices.Collect(maps.Values(domains)), nil
}
