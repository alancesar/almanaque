import sqlite3
import tempfile
import unittest
from pathlib import Path

import load


class LoadTest(unittest.TestCase):
    def setUp(self):
        self.source = sqlite3.connect(":memory:")
        self.addCleanup(self.source.close)
        self.source.execute("CREATE TABLE players (player_id TEXT, given_name TEXT, family_name TEXT, player_wikipedia_link TEXT)")
        self.source.executemany("INSERT INTO players VALUES (?, ?, ?, '')", [
            ("P-1", "Ivan", "Perišić"), ("P-2", "not applicable", "Pelé"), ("P-3", "Alan", "A'Court")])

    def rows(self, ids):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "ids.csv"
            path.write_text("player_id,fjelstul_id,short_name\n" + ids, encoding="utf-8")
            return load.read_rows(self.source, path)

    def test_joins_the_names_with_the_ids(self):
        self.assertEqual(self.rows("30,P-3,\n10,P-1,PERIŠIĆ\n20,P-2,Pelé\n"), [
            (10, "P-1", "Ivan Perišić", "PERIŠIĆ"), (20, "P-2", "Pelé", "Pelé"), (30, "P-3", "Alan A'Court", None)])

    def test_two_fifa_ids_can_be_the_same_player(self):
        self.assertEqual([r[0] for r in self.rows("10,P-1,\n11,P-1,\n")], [10, 11])

    def test_an_unknown_fjelstul_id_stops_the_load(self):
        with self.assertRaisesRegex(SystemExit, "P-9"):
            self.rows("10,P-9,\n")

    def test_replaces_the_rows_in_one_transaction(self):
        sql = load.to_sql([(10, "P-1", "Ivan Perišić", None)])
        self.assertIn("10,P-1,Ivan Perišić,\n\\.\nCOMMIT;", sql)
        self.assertLess(sql.index("ON_ERROR_STOP"), sql.index("BEGIN"))


if __name__ == "__main__":
    unittest.main()
