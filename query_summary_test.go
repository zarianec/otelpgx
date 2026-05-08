package otelpgx

import "testing"

func TestSummarizeSQL(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		sql           string
		wantOperation string
		wantTable     string
		wantSummary   string
	}{
		{
			name:          "select multiline",
			sql:           "SELECT id, email\nFROM users\nWHERE id = $1",
			wantOperation: "SELECT",
			wantTable:     "users",
			wantSummary:   "SELECT users",
		},
		{
			name:          "insert with schema",
			sql:           `INSERT INTO public.refresh_tokens (id, user_id) VALUES ($1, $2)`,
			wantOperation: "INSERT",
			wantTable:     "refresh_tokens",
			wantSummary:   "INSERT refresh_tokens",
		},
		{
			name:          "update quoted table",
			sql:           `UPDATE "users" SET email = $1 WHERE id = $2`,
			wantOperation: "UPDATE",
			wantTable:     "users",
			wantSummary:   "UPDATE users",
		},
		{
			name:          "delete only table",
			sql:           "DELETE FROM ONLY endpoints WHERE id = $1",
			wantOperation: "DELETE",
			wantTable:     "endpoints",
			wantSummary:   "DELETE endpoints",
		},
		{
			name:          "copy table",
			sql:           "COPY processor_results (request_id, step_id) FROM STDIN",
			wantOperation: "COPY",
			wantTable:     "processor_results",
			wantSummary:   "COPY processor_results",
		},
		{
			name:          "begin transaction",
			sql:           "BEGIN",
			wantOperation: "BEGIN",
			wantSummary:   "BEGIN",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := summarizeSQL(testCase.sql)
			if got.operation != testCase.wantOperation || got.table != testCase.wantTable || got.summary() != testCase.wantSummary {
				t.Fatalf(
					"summarizeSQL(%q) = (%q, %q, %q), want (%q, %q, %q)",
					testCase.sql,
					got.operation,
					got.table,
					got.summary(),
					testCase.wantOperation,
					testCase.wantTable,
					testCase.wantSummary,
				)
			}
		})
	}
}
