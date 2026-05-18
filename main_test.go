package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestCRUD_Accdb(t *testing.T) {
	testDB(t, "db/test.accdb")
}

func TestCRUD_Mdb(t *testing.T) {
	testDB(t, "db/test.mdb")
}

func testDB(t *testing.T, dbPath string) {
	t.Helper()

	t.Run("CREATE TABLE", func(t *testing.T) {
		_, _, err := queryToMapsConn(dbPath, "CREATE TABLE crud_test (id INT, name TEXT(50), score DOUBLE)")
		if err != nil {
			t.Fatalf("CREATE TABLE failed: %v", err)
		}
	})

	t.Cleanup(func() {
		queryToMapsConn(dbPath, "DROP TABLE crud_test")
	})

	t.Run("INSERT", func(t *testing.T) {
		_, _, err := queryToMapsConn(dbPath, "INSERT INTO crud_test (id, name, score) VALUES (1, 'Alice', 95.5)")
		if err != nil {
			t.Fatalf("INSERT 1 failed: %v", err)
		}
		_, _, err = queryToMapsConn(dbPath, "INSERT INTO crud_test (id, name, score) VALUES (2, 'Bob', 88.0)")
		if err != nil {
			t.Fatalf("INSERT 2 failed: %v", err)
		}
	})

	t.Run("SELECT WHERE", func(t *testing.T) {
		results, _, err := queryToMapsConn(dbPath, "SELECT * FROM crud_test WHERE id = 1")
		if err != nil {
			t.Fatalf("SELECT WHERE failed: %v", err)
		}
		if len(results) != 1 {
			t.Fatalf("expected 1 row, got %d", len(results))
		}
		if results[0]["name"] != "Alice" {
			t.Errorf("expected name=Alice, got %v", results[0]["name"])
		}
	})

	t.Run("SELECT ALL", func(t *testing.T) {
		results, _, err := queryToMapsConn(dbPath, "SELECT * FROM crud_test")
		if err != nil {
			t.Fatalf("SELECT ALL failed: %v", err)
		}
		if len(results) != 2 {
			t.Fatalf("expected 2 rows, got %d", len(results))
		}
		names := make(map[string]bool)
		for _, r := range results {
			if name, ok := r["name"].(string); ok {
				names[name] = true
			}
		}
		if !names["Alice"] || !names["Bob"] {
			t.Errorf("expected Alice and Bob, got %v", names)
		}
	})

	t.Run("UPDATE", func(t *testing.T) {
		_, _, err := queryToMapsConn(dbPath, "UPDATE crud_test SET score = 100.0 WHERE id = 1")
		if err != nil {
			t.Fatalf("UPDATE failed: %v", err)
		}

		results, _, err := queryToMapsConn(dbPath, "SELECT * FROM crud_test WHERE id = 1")
		if err != nil {
			t.Fatalf("SELECT after UPDATE failed: %v", err)
		}
		if len(results) != 1 {
			t.Fatalf("expected 1 row, got %d", len(results))
		}
		score := results[0]["score"]
		if !strings.Contains(strings.ToLower(formatValue(score)), "100") {
			t.Errorf("expected score=100, got %v", score)
		}
	})

	t.Run("DELETE", func(t *testing.T) {
		_, _, err := queryToMapsConn(dbPath, "DELETE FROM crud_test WHERE id = 2")
		if err != nil {
			t.Fatalf("DELETE failed: %v", err)
		}

		results, _, err := queryToMapsConn(dbPath, "SELECT * FROM crud_test")
		if err != nil {
			t.Fatalf("SELECT after DELETE failed: %v", err)
		}
		if len(results) != 1 {
			t.Fatalf("expected 1 row after DELETE, got %d", len(results))
		}
		if results[0]["name"] != "Alice" {
			t.Errorf("expected only Alice remaining, got %v", results[0]["name"])
		}
	})
}

func queryToMapsConn(dbPath, sql string) ([]map[string]any, []string, error) {
	conn, err := openDB(dbPath)
	if err != nil {
		return nil, nil, err
	}
	defer closeDB(conn)

	return queryToMaps(conn, sql)
}

func formatValue(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return strings.ToLower(s)
	}
	return strings.ToLower(anyString(v))
}

func anyString(v any) string {
	if v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return x
	case int64:
		return fmt.Sprintf("%d", x)
	case float64:
		return fmt.Sprintf("%g", x)
	case bool:
		return fmt.Sprintf("%t", x)
	default:
		return fmt.Sprintf("%v", x)
	}
}
