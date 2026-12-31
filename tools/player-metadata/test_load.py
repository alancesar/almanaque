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
            ("P-1", "Ivan", "Perišić"), ("P-2", "not applicable", "Pelé"), ("P-3", "Alan", "A'Court"),
            ("P-4", "Nam-il", "Kim"), ("P-5", "Young-chul", "Kim"), ("P-6", "Kenny", "Kim")])
        self.source.execute("CREATE TABLE squads (tournament_id TEXT, team_id TEXT, player_id TEXT)")
        self.source.executemany("INSERT INTO squads VALUES (?, ?, ?)", [
            ("WC-2006", "T-1", "P-4"), ("WC-2006", "T-1", "P-5"), ("WC-2006", "T-2", "P-6")])

    def rows(self, ids, wikipedia=""):
        with tempfile.TemporaryDirectory() as tmp:
            ids_file, wikipedia_file = Path(tmp) / "ids.csv", Path(tmp) / "wikipedia.csv"
            ids_file.write_text("player_id,fjelstul_id,wikipedia_title\n" + ids, encoding="utf-8")
            wikipedia_file.write_text("player_id,wikidata_id,full_name\n" + wikipedia, encoding="utf-8")
            columns = list(load.COLUMNS)
            return [dict(zip(columns, row)) for row in load.read_rows(self.source, ids_file, wikipedia_file)]

    def test_joins_the_names_with_the_ids(self):
        self.assertEqual([(r["player_id"], r["fjelstul_id"], r["name"], r["short_name"]) for r in self.rows("30,P-3,\n10,P-1,\n20,P-2,\n")], [
            (10, "P-1", "Ivan Perišić", "Perišić"), (20, "P-2", "Pelé", "Pelé"), (30, "P-3", "Alan A'Court", "A'Court")])

    def test_adds_the_full_name_and_the_wikidata_item(self):
        rows = self.rows("10,P-1,\n20,P-2,\n30,P-3,\n", "20,Q12897,Edson Arantes do Nascimento\n30,Q1,\n")
        self.assertEqual([(r["wikidata_id"], r["full_name"]) for r in rows], [
            (None, None), ("Q12897", "Edson Arantes do Nascimento"), ("Q1", None)])

    def test_names_who_is_not_in_the_source_by_the_wikipedia_title(self):
        rows = self.rows('10,,"Danilo (footballer, born 2001)"\n20,,Matěj Kovář\n')
        self.assertEqual([(r["fjelstul_id"], r["name"], r["short_name"]) for r in rows], [
            (None, "Danilo", None), (None, "Matěj Kovář", None)])

    def test_teammates_with_the_same_family_name_keep_the_full_name(self):
        self.assertEqual([r["short_name"] for r in self.rows("40,P-4,\n50,P-5,\n60,P-6,\n")], ["Nam-il Kim", "Young-chul Kim", "Kim"])

    def test_two_fifa_ids_can_be_the_same_player(self):
        self.assertEqual([r["player_id"] for r in self.rows("10,P-1,\n11,P-1,\n")], [10, 11])

    def test_an_unknown_fjelstul_id_stops_the_load(self):
        with self.assertRaisesRegex(SystemExit, "P-9"):
            self.rows("10,P-9,\n")

    def test_replaces_the_rows_in_one_transaction(self):
        sql = load.to_sql([(10, "P-1", None, "Ivan Perišić", None, None)])
        self.assertIn("10,P-1,,Ivan Perišić,,\n\\.\n", sql)
        self.assertLess(sql.index("ON_ERROR_STOP"), sql.index("BEGIN"))
        self.assertTrue(sql.endswith("COMMIT;\n"))

    def test_keeps_the_photos(self):
        sql = load.to_sql([])
        self.assertNotIn("DELETE FROM player_metadata;", sql)
        self.assertNotIn("photo", sql)
        self.assertIn("name = EXCLUDED.name", sql)


if __name__ == "__main__":
    unittest.main()
