package otelpgx

import "strings"

type querySummary struct {
	operation string
	table     string
}

func summarizeSQL(sql string) querySummary {
	tokens := tokenizeSQL(sql)
	if len(tokens) == 0 {
		return querySummary{}
	}

	operation := detectSQLOperation(tokens)
	if operation == "" {
		return querySummary{}
	}

	return querySummary{
		operation: operation,
		table:     detectSQLTable(tokens, operation),
	}
}

func (s querySummary) summary() string {
	switch {
	case s.operation == "" && s.table == "":
		return ""
	case s.table == "":
		return s.operation
	default:
		return s.operation + " " + s.table
	}
}

func tokenizeSQL(sql string) []string {
	replacer := strings.NewReplacer(
		"\n", " ",
		"\r", " ",
		"\t", " ",
		",", " ",
		"(", " ",
		")", " ",
		";", " ",
	)

	return strings.Fields(replacer.Replace(sql))
}

func detectSQLOperation(tokens []string) string {
	for _, token := range tokens {
		switch strings.ToUpper(cleanSQLToken(token)) {
		case "SELECT", "INSERT", "UPDATE", "DELETE", "COPY", "BEGIN", "COMMIT":
			return strings.ToUpper(cleanSQLToken(token))
		}
	}

	return ""
}

func detectSQLTable(tokens []string, operation string) string {
	switch operation {
	case "SELECT", "DELETE":
		return detectTableAfter(tokens, "FROM")
	case "INSERT":
		return detectTableAfter(tokens, "INTO")
	case "UPDATE", "COPY":
		return detectTableAfter(tokens, operation)
	default:
		return ""
	}
}

func detectTableAfter(tokens []string, keyword string) string {
	for i, token := range tokens {
		if strings.ToUpper(cleanSQLToken(token)) != keyword {
			continue
		}
		if i+1 >= len(tokens) {
			return ""
		}

		next := cleanSQLToken(tokens[i+1])
		if strings.EqualFold(next, "ONLY") {
			if i+2 >= len(tokens) {
				return ""
			}
			next = cleanSQLToken(tokens[i+2])
		}

		return sanitizeTableIdentifier(next)
	}

	return ""
}

func sanitizeTableIdentifier(identifier string) string {
	parts := strings.Split(cleanSQLToken(identifier), ".")
	if len(parts) == 0 {
		return ""
	}

	return cleanSQLToken(parts[len(parts)-1])
}

func cleanSQLToken(token string) string {
	return strings.Trim(token, "\"'`()[]")
}
