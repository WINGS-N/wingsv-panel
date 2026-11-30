package storage

import "testing"

func TestPageAllClientsSearch(t *testing.T) {
	st := openTemp(t)
	for _, name := range []string{"Alice", "Bob"} {
		owner := makeAdmin(t, st, name)
		for _, id := range []string{name + "-phone", name + "-tablet"} {
			if _, err := st.CreateClient(id, owner, "Device_100%", "hash-"+id, []byte("raw")); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, tc := range []struct {
		query string
		total int64
	}{
		{"", 4}, {"ALICE", 2}, {"alice phone", 1}, {"tablet", 2},
		{"_100%", 4}, {"Device_100_", 0}, {"missing", 0}, {"' OR 1=1 --", 0},
	} {
		t.Run(tc.query, func(t *testing.T) {
			clients, total, err := st.PageAllClients(1, 0, tc.query)
			if err != nil {
				t.Fatal(err)
			}
			if total != tc.total || len(clients) > 1 || (total > 0 && len(clients) != 1) {
				t.Fatalf("total=%d rows=%d, want total=%d and at most 1 row", total, len(clients), tc.total)
			}
		})
	}
	first, _, err := st.PageAllClients(1, 0, "Alice")
	if err != nil {
		t.Fatal(err)
	}
	second, total, err := st.PageAllClients(1, 1, "Alice")
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(first) != 1 || len(second) != 1 || first[0].ID == second[0].ID {
		t.Fatalf("search pagination returned overlapping or missing rows")
	}
}
