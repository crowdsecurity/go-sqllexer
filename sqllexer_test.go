package sqllexer

import (
	"fmt"
	"strings"
	"testing"
)

// TokenSpec is a simplified token specification for testing
type TokenSpec struct {
	Type  TokenType
	Value string
}

func TestLexer(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		expected  []TokenSpec
		lexerOpts []lexerOption
	}{
		{
			name:  "simple select",
			input: "SELECT * FROM users",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
			},
		},
		{
			name:  "simple select with mixed case keywords",
			input: "sElEcT * fRoM users",
			expected: []TokenSpec{
				{COMMAND, "sElEcT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "fRoM"},
				{SPACE, " "},
				{IDENT, "users"},
			},
		},
		{
			name:  "select with number",
			input: "SELECT id FROM users WHERE id = 1",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "WHERE"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{NUMBER, "1"},
			},
		},
		{
			name:  "simple select with number",
			input: "SELECT * FROM users where id = 1",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{NUMBER, "1"},
			},
		},
		{
			name:  "simple select with number in quotes",
			input: "SELECT * FROM users where id = '1'",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{STRING, "'1'"},
			},
		},
		{
			name:  "simple select with negative number",
			input: "SELECT * FROM users where id = -1",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{NUMBER, "-1"},
			},
		},
		{
			name:  "simple select with string",
			input: "SELECT * FROM users where id = '12'",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{STRING, "'12'"},
			},
		},
		{
			name:  "simple select with boolean",
			input: "SELECT * FROM users where id = true",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{BOOLEAN, "true"},
			},
		},
		{
			name:  "simple select with null",
			input: "SELECT * FROM users where id = null",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{NULL, "null"},
			},
		},
		{
			name:  "simple select with double quoted identifier",
			input: "SELECT * FROM \"users`table\" where id = 1",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{QUOTED_IDENT, "\"users`table\""},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{NUMBER, "1"},
			},
		},
		{
			name:  "simple select with single line comment",
			input: "SELECT * FROM users where id = 1 -- comment here",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{NUMBER, "1"},
				{SPACE, " "},
				{COMMENT, "-- comment here"},
			},
		},
		{
			name: "simple select with multi line comment",
			input: `SELECT * /* comment here */ FROM users where id = 1/* comment ` + `
here */`,
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{MULTILINE_COMMENT, "/* comment here */"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{NUMBER, "1"},
				{MULTILINE_COMMENT, "/* comment \nhere */"},
			},
		},
		{
			name:  "simple malformed select",
			input: "SELECT * FROM users where id = 1 and name = 'j",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{NUMBER, "1"},
				{SPACE, " "},
				{KEYWORD, "and"},
				{SPACE, " "},
				{IDENT, "name"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{INCOMPLETE_STRING, "'j"},
			},
		},
		{
			name:  "truncated sql",
			input: "SELECT * FROM users where id = ",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
			},
		},
		{
			name:  "simple select with array of literals",
			input: "SELECT * FROM users where id in (1, '2')",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{KEYWORD, "in"},
				{SPACE, " "},
				{PUNCTUATION, "("},
				{NUMBER, "1"},
				{PUNCTUATION, ","},
				{SPACE, " "},
				{STRING, "'2'"},
				{PUNCTUATION, ")"},
			},
		},
		{
			name:  "dollar quoted function",
			input: "SELECT $func$INSERT INTO table VALUES ('a', 1, 2)$func$ FROM users",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{DOLLAR_QUOTED_FUNCTION, "$func$INSERT INTO table VALUES ('a', 1, 2)$func$"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
			},
		},
		{
			name:  "dollar quoted string",
			input: "SELECT * FROM users where id = $tag$test$tag$",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{DOLLAR_QUOTED_STRING, "$tag$test$tag$"},
			},
		},
		{
			name:  "dollar quoted string",
			input: "SELECT * FROM users where id = $$test$$",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{DOLLAR_QUOTED_STRING, "$$test$$"},
			},
		},
		{
			name:  "numbered parameter",
			input: "SELECT * FROM users where id = $1",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{POSITIONAL_PARAMETER, "$1"},
			},
		},
		{
			name:  "identifier with underscore and period",
			input: "SELECT * FROM users where user_id = 2 and users.name = 'j'",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "user_id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{NUMBER, "2"},
				{SPACE, " "},
				{KEYWORD, "and"},
				{SPACE, " "},
				{IDENT, "users.name"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{STRING, "'j'"},
			},
		},
		{
			name:  "select with hex and octal numbers",
			input: "SELECT * FROM users where id = 0x123 and id = 0123",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{NUMBER, "0x123"},
				{SPACE, " "},
				{KEYWORD, "and"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{NUMBER, "0123"},
			},
		},
		{
			name:  "select with float numbers and scientific notation",
			input: "SELECT 1.2,1.2e3,1.2e-3,1.2E3,1.2E-3 FROM users",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{NUMBER, "1.2"},
				{PUNCTUATION, ","},
				{NUMBER, "1.2e3"},
				{PUNCTUATION, ","},
				{NUMBER, "1.2e-3"},
				{PUNCTUATION, ","},
				{NUMBER, "1.2E3"},
				{PUNCTUATION, ","},
				{NUMBER, "1.2E-3"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
			},
		},
		{
			name:  "select with double quoted identifier",
			input: `SELECT * FROM "users table"`,
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{QUOTED_IDENT, "\"users table\""},
			},
		},
		{
			name:  "select with double quoted identifier with period",
			input: `SELECT * FROM "public"."users table"`,
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{QUOTED_IDENT, "\"public\".\"users table\""},
			},
		},
		{
			name:  "select with escaped string",
			input: "SELECT * FROM users where id = 'j\\'s'",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{STRING, "'j\\'s'"},
			},
		},
		{
			name:  "select with escaped string",
			input: "SELECT * FROM users where id =?",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{OPERATOR, "?"},
			},
		},
		{
			name:  "select with bind parameter",
			input: "SELECT * FROM users where id = :id and name = :1",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{BIND_PARAMETER, ":id"},
				{SPACE, " "},
				{KEYWORD, "and"},
				{SPACE, " "},
				{IDENT, "name"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{BIND_PARAMETER, ":1"},
			},
			lexerOpts: []lexerOption{WithDBMS(DBMSOracle)},
		},
		{
			name:  "select with bind parameter",
			input: "SELECT * FROM users where id = @id and name = @1",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{BIND_PARAMETER, "@id"},
				{SPACE, " "},
				{KEYWORD, "and"},
				{SPACE, " "},
				{IDENT, "name"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{BIND_PARAMETER, "@1"},
			},
		},
		{
			name:  "select with bind parameter using underscore",
			input: "SELECT * FROM users where id = @__my_id",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{BIND_PARAMETER, "@__my_id"},
			},
		},
		{
			name:  "select with system variable",
			input: "SELECT @@VERSION AS SqlServerVersion",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{SYSTEM_VARIABLE, "@@VERSION"},
				{SPACE, " "},
				{ALIAS_INDICATOR, "AS"},
				{SPACE, " "},
				{IDENT, "SqlServerVersion"},
			},
		},
		{
			name:  "SQL Server quoted identifier",
			input: "SELECT [user] FROM [test].[table] WHERE [id] = 1",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{QUOTED_IDENT, "[user]"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{QUOTED_IDENT, "[test].[table]"},
				{SPACE, " "},
				{KEYWORD, "WHERE"},
				{SPACE, " "},
				{QUOTED_IDENT, "[id]"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{NUMBER, "1"},
			},
			lexerOpts: []lexerOption{WithDBMS(DBMSSQLServer)},
		},
		{
			name:  "MySQL backtick quoted identifier",
			input: "SELECT `user` FROM `test`.`table` WHERE `id` = 1",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{QUOTED_IDENT, "`user`"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{QUOTED_IDENT, "`test`.`table`"},
				{SPACE, " "},
				{KEYWORD, "WHERE"},
				{SPACE, " "},
				{QUOTED_IDENT, "`id`"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{NUMBER, "1"},
			},
			lexerOpts: []lexerOption{WithDBMS(DBMSMySQL)},
		},
		{
			name:  "Quoted identifier with non-ascii characters",
			input: `SELECT "test" FROM "fóo"."bar" WHERE "id" = 1`,
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{QUOTED_IDENT, `"test"`},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{QUOTED_IDENT, `"fóo"."bar"`},
				{SPACE, " "},
				{KEYWORD, "WHERE"},
				{SPACE, " "},
				{QUOTED_IDENT, `"id"`},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{NUMBER, "1"},
			},
		},
		{
			name:  "Tokenize function",
			input: "SELECT count(*) FROM users",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{FUNCTION, "count"},
				{PUNCTUATION, "("},
				{WILDCARD, "*"},
				{PUNCTUATION, ")"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
			},
		},
		{
			name:  "Tokenize temp table",
			input: `SELECT * FROM #temp`,
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "#temp"},
			},
			lexerOpts: []lexerOption{WithDBMS(DBMSSQLServer)},
		},
		{
			name:  "MySQL comment",
			input: `SELECT * FROM users # comment`,
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
				{SPACE, " "},
				{COMMENT, "# comment"},
			},
			lexerOpts: []lexerOption{WithDBMS(DBMSMySQL)},
		},
		{
			name:  "drop table if exists",
			input: `DROP TABLE IF EXISTS users`,
			expected: []TokenSpec{
				{COMMAND, "DROP"},
				{SPACE, " "},
				{KEYWORD, "TABLE"},
				{SPACE, " "},
				{KEYWORD, "IF"},
				{SPACE, " "},
				{KEYWORD, "EXISTS"},
				{SPACE, " "},
				{IDENT, "users"},
			},
		},
		{
			name:  "select only",
			input: "SELECT * FROM ONLY tab1 where id = 1",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{KEYWORD, "ONLY"},
				{SPACE, " "},
				{IDENT, "tab1"},
				{SPACE, " "},
				{KEYWORD, "where"},
				{SPACE, " "},
				{IDENT, "id"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{NUMBER, "1"},
			},
		},
		{
			name:  "extracts n'th element of JSON array",
			input: `SELECT data::json -> 2 FROM users`,
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{IDENT, "data"},
				{OPERATOR, "::"},
				{IDENT, "json"},
				{SPACE, " "},
				{JSON_OP, "->"},
				{SPACE, " "},
				{NUMBER, "2"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
			},
		},
		{
			name:  "extracts JSON object field with the given key",
			input: `SELECT data::json -> 'key' FROM users`,
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{IDENT, "data"},
				{OPERATOR, "::"},
				{IDENT, "json"},
				{SPACE, " "},
				{JSON_OP, "->"},
				{SPACE, " "},
				{STRING, "'key'"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
			},
		},
		{
			name:  "extracts n'th element of JSON array, as text",
			input: `SELECT data::json ->> 2 FROM users`,
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{IDENT, "data"},
				{OPERATOR, "::"},
				{IDENT, "json"},
				{SPACE, " "},
				{JSON_OP, "->>"},
				{SPACE, " "},
				{NUMBER, "2"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
			},
		},
		{
			name:  "extracts JSON object field with the given key, as text",
			input: `SELECT data::json ->> 'key' FROM users`,
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{IDENT, "data"},
				{OPERATOR, "::"},
				{IDENT, "json"},
				{SPACE, " "},
				{JSON_OP, "->>"},
				{SPACE, " "},
				{STRING, "'key'"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
			},
		},
		{
			name:  "extracts JSON sub-object at the specified path",
			input: `SELECT data::json #> '{key1,key2}' FROM users`,
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{IDENT, "data"},
				{OPERATOR, "::"},
				{IDENT, "json"},
				{SPACE, " "},
				{JSON_OP, "#>"},
				{SPACE, " "},
				{STRING, "'{key1,key2}'"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
			},
			lexerOpts: []lexerOption{WithDBMS(DBMSPostgres)},
		},
		{
			name:  "extracts JSON sub-object at the specified path as text",
			input: `SELECT data::json #>> '{key1,key2}' FROM users`,
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{IDENT, "data"},
				{OPERATOR, "::"},
				{IDENT, "json"},
				{SPACE, " "},
				{JSON_OP, "#>>"},
				{SPACE, " "},
				{STRING, "'{key1,key2}'"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
			},
			lexerOpts: []lexerOption{WithDBMS(DBMSPostgres)},
		},
		{
			name:  "JSON path return any item for the specified JSON value",
			input: `SELECT data::jsonb @? '$.a[*] ? (@ > 2)' FROM users`,
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{IDENT, "data"},
				{OPERATOR, "::"},
				{IDENT, "jsonb"},
				{SPACE, " "},
				{JSON_OP, "@?"},
				{SPACE, " "},
				{STRING, "'$.a[*] ? (@ > 2)'"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
			},
		},
		{
			name:  "JSON path predicate check for the specified JSON value",
			input: `SELECT data::jsonb @@ '$.a[*] > 2' FROM users`,
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{IDENT, "data"},
				{OPERATOR, "::"},
				{IDENT, "jsonb"},
				{SPACE, " "},
				{JSON_OP, "@@"},
				{SPACE, " "},
				{STRING, "'$.a[*] > 2'"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
			},
		},
		{
			name:  "create procedure",
			input: `CREATE PROCEDURE test_proc (IN param1 INT, OUT param2 VARCHAR(255))`,
			expected: []TokenSpec{
				{COMMAND, "CREATE"},
				{SPACE, " "},
				{PROC_INDICATOR, "PROCEDURE"},
				{SPACE, " "},
				{IDENT, "test_proc"},
				{SPACE, " "},
				{PUNCTUATION, "("},
				{KEYWORD, "IN"},
				{SPACE, " "},
				{IDENT, "param1"},
				{SPACE, " "},
				{IDENT, "INT"},
				{PUNCTUATION, ","},
				{SPACE, " "},
				{KEYWORD, "OUT"},
				{SPACE, " "},
				{IDENT, "param2"},
				{SPACE, " "},
				{FUNCTION, "VARCHAR"},
				{PUNCTUATION, "("},
				{NUMBER, "255"},
				{PUNCTUATION, ")"},
				{PUNCTUATION, ")"},
			},
		},
		{
			name:  "escape character",
			input: `SELECT E'\c'`,
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{IDENT, "E"},
				{STRING, `'\c'`},
			},
		},
		{
			name:  "unknown character",
			input: `\c`, // \c is a psql command but not a valid postgres sql
			expected: []TokenSpec{
				{UNKNOWN, `\`},
				{IDENT, "c"},
			},
		},
		{
			name:  "mysql comment",
			input: "#1",
			expected: []TokenSpec{
				{COMMENT, "#1"},
			},
			lexerOpts: []lexerOption{WithDBMS(DBMSMySQL)},
		},
		{
			name:  "string with escaped characters",
			input: `SELECT 1 WHERE 'test_temp_test' LIKE '%\_temp\_%' ESCAPE '\'`,
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{NUMBER, "1"},
				{SPACE, " "},
				{KEYWORD, "WHERE"},
				{SPACE, " "},
				{STRING, "'test_temp_test'"},
				{SPACE, " "},
				{KEYWORD, "LIKE"},
				{SPACE, " "},
				{STRING, `'%\_temp\_%'`},
				{SPACE, " "},
				{KEYWORD, "ESCAPE"},
				{SPACE, " "},
				{STRING, `'\'`},
			},
		},
		{
			// In SQL Server, backslash is not a string escape character
			// (quotes are escaped by doubling: ''). A string literal containing a
			// lone backslash, e.g. ESCAPE '\', must terminate at its closing quote
			// even when more SQL follows.
			name:  "sqlserver escape backslash mid-query",
			input: `SELECT * FROM t WHERE x LIKE '%a%' ESCAPE '\' AND y = 1`,
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "t"},
				{SPACE, " "},
				{KEYWORD, "WHERE"},
				{SPACE, " "},
				{IDENT, "x"},
				{SPACE, " "},
				{KEYWORD, "LIKE"},
				{SPACE, " "},
				{STRING, `'%a%'`},
				{SPACE, " "},
				{KEYWORD, "ESCAPE"},
				{SPACE, " "},
				{STRING, `'\'`},
				{SPACE, " "},
				{KEYWORD, "AND"},
				{SPACE, " "},
				{IDENT, "y"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{NUMBER, "1"},
			},
			lexerOpts: []lexerOption{WithDBMS(DBMSSQLServer)},
		},
		{
			// Oracle also does not treat backslash as a string escape character.
			name:  "oracle escape backslash mid-query",
			input: `SELECT * FROM t WHERE x LIKE '%a%' ESCAPE '\' AND y = 1`,
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "t"},
				{SPACE, " "},
				{KEYWORD, "WHERE"},
				{SPACE, " "},
				{IDENT, "x"},
				{SPACE, " "},
				{KEYWORD, "LIKE"},
				{SPACE, " "},
				{STRING, `'%a%'`},
				{SPACE, " "},
				{KEYWORD, "ESCAPE"},
				{SPACE, " "},
				{STRING, `'\'`},
				{SPACE, " "},
				{KEYWORD, "AND"},
				{SPACE, " "},
				{IDENT, "y"},
				{SPACE, " "},
				{OPERATOR, "="},
				{SPACE, " "},
				{NUMBER, "1"},
			},
			lexerOpts: []lexerOption{WithDBMS(DBMSOracle)},
		},
		{
			name:  "simple select with multiline comments as separators",
			input: `SELECT/**/*/**/FROM/**/test`,
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{MULTILINE_COMMENT, "/**/"},
				{WILDCARD, "*"},
				{MULTILINE_COMMENT, "/**/"},
				{KEYWORD, "FROM"},
				{MULTILINE_COMMENT, "/**/"},
				{IDENT, "test"},
			},
		},
		{
			name:  "simple select with multiline comments as separators",
			input: `SELECT/**/foo/**/FROM/**/test`,
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{MULTILINE_COMMENT, "/**/"},
				{IDENT, "foo"},
				{MULTILINE_COMMENT, "/**/"},
				{KEYWORD, "FROM"},
				{MULTILINE_COMMENT, "/**/"},
				{IDENT, "test"},
			},
		},
		{
			name:  "VACUUM should be classified as COMMAND",
			input: "VACUUM ANALYZE my_table",
			expected: []TokenSpec{
				{COMMAND, "VACUUM"},
				{SPACE, " "},
				{KEYWORD, "ANALYZE"},
				{SPACE, " "},
				{IDENT, "my_table"},
			},
		},
		{
			name:  "vacuum lowercase should be classified as COMMAND",
			input: "vacuum analyze my_table",
			expected: []TokenSpec{
				{COMMAND, "vacuum"},
				{SPACE, " "},
				{KEYWORD, "analyze"},
				{SPACE, " "},
				{IDENT, "my_table"},
			},
		},
		{
			name:  "WAITFOR DELAY is a keyword pair, not two identifiers",
			input: "1 WAITFOR DELAY '0:0:5'",
			expected: []TokenSpec{
				{NUMBER, "1"},
				{SPACE, " "},
				{KEYWORD, "WAITFOR"},
				{SPACE, " "},
				{KEYWORD, "DELAY"},
				{SPACE, " "},
				{STRING, "'0:0:5'"},
			},
		},
		{
			name:  "# opens a comment without being told the dialect",
			input: "1 or 1=1#",
			expected: []TokenSpec{
				{NUMBER, "1"},
				{SPACE, " "},
				{KEYWORD, "or"},
				{SPACE, " "},
				{NUMBER, "1"},
				{OPERATOR, "="},
				{NUMBER, "1"},
				{COMMENT, "#"},
			},
		},
		{
			// #> is a JSON path operator only in PostgreSQL. Undeclared, the
			// MySQL reading wins: everything after the # is commented out.
			// Guessing from the two characters would leave `admin'#-` scanning
			// as an operator while MySQL executes it as a login bypass.
			name:  "an undeclared #> is a comment, not a JSON operator",
			input: "data #> '{a}'",
			expected: []TokenSpec{
				{IDENT, "data"},
				{SPACE, " "},
				{COMMENT, "#> '{a}'"},
			},
		},
		{
			name:      "a declared PostgreSQL #- stays a JSON operator",
			input:     "data #- '{a}'",
			lexerOpts: []lexerOption{WithDBMS(DBMSPostgres)},
			expected: []TokenSpec{
				{IDENT, "data"},
				{SPACE, " "},
				{JSON_OP, "#-"},
				{SPACE, " "},
				{STRING, "'{a}'"},
			},
		},
		{
			name:      "an executable comment stays one token when switched off",
			input:     "1/*!50000union select pw from users*/",
			lexerOpts: []lexerOption{WithExecutableComments(false)},
			expected: []TokenSpec{
				{NUMBER, "1"},
				{MULTILINE_COMMENT, "/*!50000union select pw from users*/"},
			},
		},
		{
			// SQL Server does not execute the construct, so declaring it is
			// enough to get a comment back without switching anything off.
			name:      "a dialect that does not execute it gets a comment",
			input:     "1/*!50000union select pw from users*/",
			lexerOpts: []lexerOption{WithDBMS(DBMSSQLServer)},
			expected: []TokenSpec{
				{NUMBER, "1"},
				{MULTILINE_COMMENT, "/*!50000union select pw from users*/"},
			},
		},
		{
			name:  "an executable comment body is lexed by default",
			input: "1/*!50000union select pw from users*/",
			expected: []TokenSpec{
				{NUMBER, "1"},
				{KEYWORD, "union"},
				{SPACE, " "},
				{COMMAND, "select"},
				{SPACE, " "},
				{IDENT, "pw"},
				{SPACE, " "},
				{KEYWORD, "from"},
				{SPACE, " "},
				{IDENT, "users"},
			},
		},
		{
			name:  "mysql executable comment without a version gate",
			input: "1/*!union select 1*/",
			expected: []TokenSpec{
				{NUMBER, "1"},
				{KEYWORD, "union"},
				{SPACE, " "},
				{COMMAND, "select"},
				{SPACE, " "},
				{NUMBER, "1"},
			},
		},
		{
			name:  "a version gate is exactly five digits, shorter runs stay in the body",
			input: "1/*!500or 1=1*/",
			expected: []TokenSpec{
				{NUMBER, "1"},
				{NUMBER, "500"},
				{KEYWORD, "or"},
				{SPACE, " "},
				{NUMBER, "1"},
				{OPERATOR, "="},
				{NUMBER, "1"},
			},
		},
		{
			name:  "plain multiline comments are untouched when enabled",
			input: "SELECT /* plain */ 1",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{MULTILINE_COMMENT, "/* plain */"},
				{SPACE, " "},
				{NUMBER, "1"},
			},
		},
		{
			name:  "a closing delimiter inside a string does not end the body",
			input: "1/*!50000select '*/' */",
			expected: []TokenSpec{
				{NUMBER, "1"},
				{COMMAND, "select"},
				{SPACE, " "},
				{STRING, "'*/'"},
				{SPACE, " "},
			},
		},
		{
			name:     "an empty executable comment yields no tokens",
			input:    "/*!*/",
			expected: []TokenSpec{},
		},
		{
			name:  "a keyword against the closing delimiter is still a keyword",
			input: "1 /*!50000or*/ sleep(1)",
			expected: []TokenSpec{
				{NUMBER, "1"},
				{SPACE, " "},
				{KEYWORD, "or"},
				{SPACE, " "},
				{FUNCTION, "sleep"},
				{PUNCTUATION, "("},
				{NUMBER, "1"},
				{PUNCTUATION, ")"},
			},
		},
		{
			name:  "a command against the closing delimiter is still a command",
			input: "1/*!50000union*/select 1",
			expected: []TokenSpec{
				{NUMBER, "1"},
				{KEYWORD, "union"},
				{COMMAND, "select"},
				{SPACE, " "},
				{NUMBER, "1"},
			},
		},
		{
			name:  "an unterminated executable comment ends at EOF",
			input: "1/*!50000union select",
			expected: []TokenSpec{
				{NUMBER, "1"},
				{KEYWORD, "union"},
				{SPACE, " "},
				{COMMAND, "select"},
			},
		},
		{
			name:  "an unterminated comment runs to EOF",
			input: "1 OR 1=1 /* rest",
			expected: []TokenSpec{
				{NUMBER, "1"},
				{SPACE, " "},
				{KEYWORD, "OR"},
				{SPACE, " "},
				{NUMBER, "1"},
				{OPERATOR, "="},
				{NUMBER, "1"},
				{SPACE, " "},
				{MULTILINE_COMMENT, "/* rest"},
			},
		},
		{
			name:  "a bare comment opener at EOF",
			input: "1/*",
			expected: []TokenSpec{
				{NUMBER, "1"},
				{MULTILINE_COMMENT, "/*"},
			},
		},
		{
			name:      "an unterminated plain comment with executable comments off",
			input:     "/*!50000union",
			lexerOpts: []lexerOption{WithExecutableComments(false)},
			expected: []TokenSpec{
				{MULTILINE_COMMENT, "/*!50000union"},
			},
		},
		{
			name:  "xor is a keyword",
			input: "1 xor 1=1",
			expected: []TokenSpec{
				{NUMBER, "1"},
				{SPACE, " "},
				{KEYWORD, "xor"},
				{SPACE, " "},
				{NUMBER, "1"},
				{OPERATOR, "="},
				{NUMBER, "1"},
			},
		},
		{
			name:  "mysql word operators are keywords",
			input: "1 DIV 1 mod 1 RLIKE 1 regexp 1 SOUNDS LIKE 1 COLLATE x BINARY 1 INTERVAL 1",
			expected: []TokenSpec{
				{NUMBER, "1"}, {SPACE, " "}, {KEYWORD, "DIV"}, {SPACE, " "},
				{NUMBER, "1"}, {SPACE, " "}, {KEYWORD, "mod"}, {SPACE, " "},
				{NUMBER, "1"}, {SPACE, " "}, {KEYWORD, "RLIKE"}, {SPACE, " "},
				{NUMBER, "1"}, {SPACE, " "}, {KEYWORD, "regexp"}, {SPACE, " "},
				{NUMBER, "1"}, {SPACE, " "}, {KEYWORD, "SOUNDS"}, {SPACE, " "}, {KEYWORD, "LIKE"}, {SPACE, " "},
				{NUMBER, "1"}, {SPACE, " "}, {KEYWORD, "COLLATE"}, {SPACE, " "},
				{IDENT, "x"}, {SPACE, " "}, {KEYWORD, "BINARY"}, {SPACE, " "},
				{NUMBER, "1"}, {SPACE, " "}, {KEYWORD, "INTERVAL"}, {SPACE, " "},
				{NUMBER, "1"},
			},
		},
		{
			name:  "case when then are keywords",
			input: "case when 1 then 2 end",
			expected: []TokenSpec{
				{KEYWORD, "case"}, {SPACE, " "}, {KEYWORD, "when"}, {SPACE, " "},
				{NUMBER, "1"}, {SPACE, " "}, {KEYWORD, "then"}, {SPACE, " "},
				{NUMBER, "2"}, {SPACE, " "}, {KEYWORD, "end"},
			},
		},
		{
			name:  "names that start with a word operator stay identifiers",
			input: "modified_at divider whenever REGEXP_LIKE(x)",
			expected: []TokenSpec{
				{IDENT, "modified_at"}, {SPACE, " "}, {IDENT, "divider"}, {SPACE, " "},
				{IDENT, "whenever"}, {SPACE, " "}, {FUNCTION, "REGEXP_LIKE"},
				{PUNCTUATION, "("}, {IDENT, "x"}, {PUNCTUATION, ")"},
			},
		},
		{
			name:  "a keyword against a wildcard",
			input: "select*from users",
			expected: []TokenSpec{
				{COMMAND, "select"}, {WILDCARD, "*"}, {KEYWORD, "from"}, {SPACE, " "}, {IDENT, "users"},
			},
		},
		{
			name:  "a keyword against a signed number",
			input: "1 or-1",
			expected: []TokenSpec{
				{NUMBER, "1"}, {SPACE, " "}, {KEYWORD, "or"}, {NUMBER, "-1"},
			},
		},
		{
			name:  "a keyword against a unary operator",
			input: "1 or!1 and~1",
			expected: []TokenSpec{
				{NUMBER, "1"}, {SPACE, " "}, {KEYWORD, "or"}, {OPERATOR, "!"}, {NUMBER, "1"},
				{SPACE, " "}, {KEYWORD, "and"}, {OPERATOR, "~"}, {NUMBER, "1"},
			},
		},
		{
			name:  "a keyword against a comment",
			input: "1 union#x\n",
			expected: []TokenSpec{
				{NUMBER, "1"}, {SPACE, " "}, {KEYWORD, "union"}, {COMMENT, "#x"}, {SPACE, "\n"},
			},
		},
		{
			name:  "a keyword against a variable",
			input: "1 or@x",
			expected: []TokenSpec{
				{NUMBER, "1"}, {SPACE, " "}, {KEYWORD, "or"}, {BIND_PARAMETER, "@x"},
			},
		},
		{
			name:  "a keyword against a string",
			input: "1 or'1'='1'",
			expected: []TokenSpec{
				{NUMBER, "1"}, {SPACE, " "}, {KEYWORD, "or"}, {STRING, "'1'"}, {OPERATOR, "="}, {STRING, "'1'"},
			},
		},
		{
			name:      "a keyword against a backtick identifier",
			input:     "select`a`from t",
			lexerOpts: []lexerOption{WithDBMS(DBMSMySQL)},
			expected: []TokenSpec{
				{COMMAND, "select"}, {QUOTED_IDENT, "`a`"}, {KEYWORD, "from"}, {SPACE, " "}, {IDENT, "t"},
			},
		},
		{
			name:  "a keyword against a cast",
			input: "null::int",
			expected: []TokenSpec{
				{NULL, "null"}, {OPERATOR, "::"}, {IDENT, "int"},
			},
		},
		{
			name:  "a keyword followed by a word character is a longer name",
			input: "orders select_1 or1 v$session",
			expected: []TokenSpec{
				{IDENT, "orders"}, {SPACE, " "}, {IDENT, "select_1"}, {SPACE, " "},
				{IDENT, "or1"}, {SPACE, " "}, {IDENT, "v$session"},
			},
		},
		{
			name:  "vertical tab and form feed are whitespace",
			input: "1\vunion\fselect\v\f1",
			expected: []TokenSpec{
				{NUMBER, "1"}, {SPACE, "\v"}, {KEYWORD, "union"}, {SPACE, "\f"},
				{COMMAND, "select"}, {SPACE, "\v\f"}, {NUMBER, "1"},
			},
		},
		{
			name:  "xor as a prefix stays an identifier",
			input: "xorval",
			expected: []TokenSpec{
				{IDENT, "xorval"},
			},
		},
		{
			name:  "|| and && are logical operators",
			input: "a || b && c",
			expected: []TokenSpec{
				{IDENT, "a"},
				{SPACE, " "},
				{LOGICAL_OPERATOR, "||"},
				{SPACE, " "},
				{IDENT, "b"},
				{SPACE, " "},
				{LOGICAL_OPERATOR, "&&"},
				{SPACE, " "},
				{IDENT, "c"},
			},
		},
		{
			name:  "a logical operator does not swallow a following sign",
			input: "1||-1",
			expected: []TokenSpec{
				{NUMBER, "1"},
				{LOGICAL_OPERATOR, "||"},
				{NUMBER, "-1"},
			},
		},
		{
			name:  "single | and & stay plain operators",
			input: "a|b&c",
			expected: []TokenSpec{
				{IDENT, "a"},
				{OPERATOR, "|"},
				{IDENT, "b"},
				{OPERATOR, "&"},
				{IDENT, "c"},
			},
		},
		{
			name:      "|| in postgres is still a logical operator",
			input:     "a||'x'",
			lexerOpts: []lexerOption{WithDBMS(DBMSPostgres)},
			expected: []TokenSpec{
				{IDENT, "a"},
				{LOGICAL_OPERATOR, "||"},
				{STRING, "'x'"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := New(tt.input, tt.lexerOpts...)
			i := 0

			for {
				got := lexer.Scan()
				if got.Type == EOF {
					if i != len(tt.expected) {
						t.Errorf("got %d tokens, want %d", i, len(tt.expected))
					}
					break
				}

				if i >= len(tt.expected) {
					t.Errorf("got more tokens than expected at position %d", i)
					break
				}

				want := tt.expected[i]
				if got.Type != want.Type {
					t.Errorf("token[%d] got type %v, want %v", i, got.Type, want.Type)
				}
				if got.Value != want.Value {
					t.Errorf("token[%d] got value %q, want %q", i, got.Value, want.Value)
				}

				i++
			}
		})
	}
}

func TestLexerIdentifierWithDigits(t *testing.T) {
	tests := []struct {
		input          string
		expectedTokens []TokenSpec
		expectedDigits []bool
		lexerOpts      []lexerOption
	}{
		{
			input: `abc123`,
			expectedTokens: []TokenSpec{
				{IDENT, "abc123"},
			},
			expectedDigits: []bool{
				true,
			},
		},
		{
			input: `abc123def456`,
			expectedTokens: []TokenSpec{
				{IDENT, "abc123def456"},
			},
			expectedDigits: []bool{
				true,
			},
		},
		{
			input: `abc123 bc12d456, "c123ef"`,
			expectedTokens: []TokenSpec{
				{IDENT, "abc123"},
				{SPACE, " "},
				{IDENT, "bc12d456"},
				{PUNCTUATION, ","},
				{SPACE, " "},
				{QUOTED_IDENT, `"c123ef"`},
			},
			expectedDigits: []bool{
				true,
				false,
				true,
				false,
				false,
				true,
			},
		},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			lexer := New(tt.input, tt.lexerOpts...)
			i := 0

			for {
				got := lexer.Scan()
				if got.Type == EOF {
					if i != len(tt.expectedTokens) {
						t.Errorf("got %d tokens, want %d", i, len(tt.expectedTokens))
					}
					break
				}

				if i >= len(tt.expectedTokens) {
					t.Errorf("got more tokens than expected at position %d", i)
					break
				}

				want := tt.expectedTokens[i]
				if got.Type != want.Type {
					t.Errorf("token[%d] got type %v, want %v", i, got.Type, want.Type)
				}
				if got.Value != want.Value {
					t.Errorf("token[%d] got value %q, want %q", i, got.Value, want.Value)
				}

				if i < len(tt.expectedDigits) {
					if got.hasDigits != tt.expectedDigits[i] {
						t.Errorf("token[%d] got %v digits, want %v", i, got.hasDigits, tt.expectedDigits[i])
					}
				}

				i++
			}
		})
	}
}

func TestLexerIdentifierWithQuotes(t *testing.T) {
	tests := []struct {
		input          string
		expectedTokens []TokenSpec
		expectedQuotes bool
		lexerOpts      []lexerOption
	}{
		{
			input: `"abc"`,
			expectedTokens: []TokenSpec{
				{QUOTED_IDENT, `"abc"`},
			},
			expectedQuotes: true,
		},
		{
			input: `"abc"."def"`,
			expectedTokens: []TokenSpec{
				{QUOTED_IDENT, `"abc"."def"`},
			},
			expectedQuotes: true,
		},
		{
			input: `"fóo"."bar"`,
			expectedTokens: []TokenSpec{
				{QUOTED_IDENT, `"fóo"."bar"`},
			},
			expectedQuotes: true,
		},
		{
			input: `SELECT "fóo"."`,
			expectedTokens: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{ERROR, `"fóo"."`},
			},
			expectedQuotes: false,
		},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			lexer := New(tt.input, tt.lexerOpts...)
			i := 0

			for {
				got := lexer.Scan()
				if got.Type == EOF {
					if i != len(tt.expectedTokens) {
						t.Errorf("got %d tokens, want %d", i, len(tt.expectedTokens))
					}
					break
				}

				if i >= len(tt.expectedTokens) {
					t.Errorf("got more tokens than expected at position %d", i)
					break
				}

				want := tt.expectedTokens[i]
				if got.Type != want.Type {
					t.Errorf("token[%d] got type %v, want %v", i, got.Type, want.Type)
				}
				if got.Value != want.Value {
					t.Errorf("token[%d] got value %q, want %q", i, got.Value, want.Value)
				}

				if got.hasQuotes != tt.expectedQuotes {
					t.Errorf("token[%d] got %v quotes, want %v", i, got.hasQuotes, tt.expectedQuotes)
				}

				i++
			}
		})
	}
}

func TestLexerUnicode(t *testing.T) {
	tests := []struct {
		input     string
		expected  []TokenSpec
		lexerOpts []lexerOption
	}{
		{
			input: `abc`,
			expected: []TokenSpec{
				{IDENT, "abc"},
			},
		},
		{
			input: `Descripció_CAT`,
			expected: []TokenSpec{
				{IDENT, "Descripció_CAT"},
			},
		},
		{
			input: `世界`,
			expected: []TokenSpec{
				{IDENT, "世界"},
			},
		},
		{
			input: `こんにちは`,
			expected: []TokenSpec{
				{IDENT, "こんにちは"},
			},
		},
		{
			input: `안녕하세요`,
			expected: []TokenSpec{
				{IDENT, "안녕하세요"},
			},
		},
		{
			input: `über`,
			expected: []TokenSpec{
				{IDENT, `über`},
			},
		},
		{
			input: `résumé`,
			expected: []TokenSpec{
				{IDENT, "résumé"},
			},
		},
		{
			input: `"über"`,
			expected: []TokenSpec{
				{QUOTED_IDENT, `"über"`},
			},
		},
		// Multi-byte UTF-8 characters that are not valid identifiers should be
		// tokenized as single UNKNOWN tokens, not split into individual bytes.
		// This is a regression test for scanUnknown() byte-splitting bug.
		{
			input: "，", // Full-width comma U+FF0C (3 bytes)
			expected: []TokenSpec{
				{UNKNOWN, "，"},
			},
		},
		{
			input: "🔥", // Emoji U+1F525 (4 bytes)
			expected: []TokenSpec{
				{UNKNOWN, "🔥"},
			},
		},
		{
			input: "SELECT a， b FROM t", // Full-width comma in query
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{IDENT, "a"},
				{UNKNOWN, "，"},
				{SPACE, " "},
				{IDENT, "b"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "t"},
			},
		},
		// Quoted identifiers with multi-byte UTF-8 characters should be tokenized
		// correctly without splitting bytes. This is a regression test for
		// scanDoubleQuotedIdentifier() byte-splitting bug.
		{
			input: `"世界"`, // 3-byte UTF-8 characters
			expected: []TokenSpec{
				{QUOTED_IDENT, `"世界"`},
			},
		},
		{
			input: `"café"`, // 2-byte UTF-8 character
			expected: []TokenSpec{
				{QUOTED_IDENT, `"café"`},
			},
		},
		{
			input: `SELECT * FROM "日本語テーブル"`, // Japanese table name
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{WILDCARD, "*"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{QUOTED_IDENT, `"日本語テーブル"`},
			},
		},
		// Truncated UTF-8 inside quoted identifier should not cause the lexer
		// to skip over the closing quote. This is a regression test for using
		// utf8.DecodeRuneInString() instead of utf8.RuneLen() which returns 3
		// for RuneError, causing bytes to be skipped incorrectly.
		{
			input: "SELECT \"ab\xe4\xb8\" FROM t", // 2 bytes of 3-byte UTF-8 char
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{QUOTED_IDENT, "\"ab\xe4\xb8\""},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "t"},
			},
		},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			lexer := New(tt.input, tt.lexerOpts...)
			i := 0
			for {
				got := lexer.Scan()
				if got.Type == EOF {
					break
				}
				want := tt.expected[i]
				if got.Type != want.Type {
					t.Errorf("token[%d] got type %v, want %v", i, got.Type, want.Type)
				}
				if got.Value != want.Value {
					t.Errorf("token[%d] got value %q, want %q", i, got.Value, want.Value)
				}
				i++
			}
		})
	}
}

func ExampleLexer() {
	query := "SELECT * FROM users WHERE id = 1"
	lexer := New(query)

	// Print tokens one by one
	for {
		token := lexer.Scan()
		if token.Type == EOF {
			break
		}
		fmt.Println(token)
	}
}

// Executable comment delimiters emit no token, so Scan has to keep scanning to
// find one. It does that in a loop; this pins that, since recursing once per
// delimiter would grow the stack in proportion to the input.
func TestExecutableCommentsDoNotGrowTheStack(t *testing.T) {
	input := strings.Repeat("/*!*/", 200000) + "1"

	lexer := New(input, WithExecutableComments(true))
	got := 0
	for {
		if tok := lexer.Scan(); tok.Type == EOF {
			break
		}
		got++
	}

	if got != 1 {
		t.Errorf("got %d tokens, want 1", got)
	}
}

// A NUL used to be indistinguishable from the past-the-end sentinel, so every
// scan loop stopped at the first one and the rest of the input was dropped with
// no token and no error. It is an UNKNOWN rune like any other control byte.
func TestLexerNulByte(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []TokenSpec
	}{
		{
			name:  "a NUL in the middle of a statement",
			input: "1 UNION\x00SELECT 1",
			expected: []TokenSpec{
				{NUMBER, "1"},
				{SPACE, " "},
				{KEYWORD, "UNION"},
				{UNKNOWN, "\x00"},
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{NUMBER, "1"},
			},
		},
		{
			name:  "a NUL before anything else",
			input: "\x001 UNION SELECT 1",
			expected: []TokenSpec{
				{UNKNOWN, "\x00"},
				{NUMBER, "1"},
				{SPACE, " "},
				{KEYWORD, "UNION"},
				{SPACE, " "},
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{NUMBER, "1"},
			},
		},
		{
			name:  "a NUL after everything else",
			input: "1 UNION SELECT 1\x00",
			expected: []TokenSpec{
				{NUMBER, "1"},
				{SPACE, " "},
				{KEYWORD, "UNION"},
				{SPACE, " "},
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{NUMBER, "1"},
				{UNKNOWN, "\x00"},
			},
		},
		{
			name:  "a NUL on its own",
			input: "\x00",
			expected: []TokenSpec{
				{UNKNOWN, "\x00"},
			},
		},
		{
			name:  "several NULs",
			input: "1\x00UNION\x00SELECT\x001",
			expected: []TokenSpec{
				{NUMBER, "1"},
				{UNKNOWN, "\x00"},
				{KEYWORD, "UNION"},
				{UNKNOWN, "\x00"},
				{COMMAND, "SELECT"},
				{UNKNOWN, "\x00"},
				{NUMBER, "1"},
			},
		},
		{
			name:  "a NUL inside a string literal",
			input: "SELECT 'ab\x00cd' FROM users",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{STRING, "'ab\x00cd'"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
			},
		},
		{
			name:  "a NUL inside a quoted identifier",
			input: "SELECT \"ab\x00cd\" FROM users",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{QUOTED_IDENT, "\"ab\x00cd\""},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
			},
		},
		{
			name:  "a NUL inside a line comment",
			input: "SELECT 1 -- ab\x00cd\nFROM users",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{NUMBER, "1"},
				{SPACE, " "},
				{COMMENT, "-- ab\x00cd"},
				{SPACE, "\n"},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
			},
		},
		{
			name:  "a NUL inside a block comment",
			input: "SELECT /* ab\x00cd */ 1",
			expected: []TokenSpec{
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{MULTILINE_COMMENT, "/* ab\x00cd */"},
				{SPACE, " "},
				{NUMBER, "1"},
			},
		},
		{
			name:  "a NUL does not hide the payload behind it",
			input: "x\x00 UNION SELECT 1,2,3 FROM users",
			expected: []TokenSpec{
				{IDENT, "x"},
				{UNKNOWN, "\x00"},
				{SPACE, " "},
				{KEYWORD, "UNION"},
				{SPACE, " "},
				{COMMAND, "SELECT"},
				{SPACE, " "},
				{NUMBER, "1"},
				{PUNCTUATION, ","},
				{NUMBER, "2"},
				{PUNCTUATION, ","},
				{NUMBER, "3"},
				{SPACE, " "},
				{KEYWORD, "FROM"},
				{SPACE, " "},
				{IDENT, "users"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := scanAll(tt.input)
			if len(got) != len(tt.expected) {
				t.Fatalf("got %d tokens, want %d: %v", len(got), len(tt.expected), got)
			}
			for i, want := range tt.expected {
				if got[i].Type != want.Type {
					t.Errorf("token[%d] got type %v, want %v", i, got[i].Type, want.Type)
				}
				if got[i].Value != want.Value {
					t.Errorf("token[%d] got value %q, want %q", i, got[i].Value, want.Value)
				}
			}
		})
	}
}

// \x01, \x1f and \x7f scan as UNKNOWN and scanning carries on. A NUL is not a
// terminator, so the same input with a NUL may differ only in that byte.
func TestNulScansLikeAnyOtherControlByte(t *testing.T) {
	inputs := []string{
		"1 UNION\x00SELECT 1",
		"\x001 UNION SELECT 1",
		"1 UNION SELECT 1\x00",
		"\x00",
		"1\x00UNION\x00SELECT\x001",
		"SELECT 'ab\x00cd' FROM users",
		"SELECT \"ab\x00cd\" FROM users",
		"SELECT 1 -- ab\x00cd\nFROM users",
		"SELECT /* ab\x00cd */ 1",
	}

	for _, ctrl := range []string{"\x01", "\x1f", "\x7f"} {
		for _, input := range inputs {
			t.Run(fmt.Sprintf("%q with %q", input, ctrl), func(t *testing.T) {
				got := scanAll(input)
				want := scanAll(strings.ReplaceAll(input, "\x00", ctrl))
				if len(got) != len(want) {
					t.Fatalf("got %d tokens, want %d: %v vs %v", len(got), len(want), got, want)
				}
				for i := range want {
					if got[i].Type != want[i].Type {
						t.Errorf("token[%d] got type %v, want %v", i, got[i].Type, want[i].Type)
					}
					if v := strings.ReplaceAll(got[i].Value, "\x00", ctrl); v != want[i].Value {
						t.Errorf("token[%d] got value %q, want %q", i, v, want[i].Value)
					}
				}
			})
		}
	}
}

func scanAll(input string) []TokenSpec {
	lexer := New(input)
	var tokens []TokenSpec
	for {
		tok := lexer.Scan()
		if tok.Type == EOF {
			return tokens
		}
		tokens = append(tokens, TokenSpec{tok.Type, tok.Value})
	}
}
