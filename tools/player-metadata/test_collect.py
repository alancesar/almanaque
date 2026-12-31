import sqlite3
import tempfile
import unittest
from pathlib import Path

import collect


def page(wikitext, item="Q1", title="Pelé"):
    return {"title": title, "revisions": [{"slots": {"main": {"content": wikitext}}}], "pageprops": {"wikibase_item": item}}


PELE = """{{short description|Brazilian footballer}}
{{Infobox football biography
| name = Pelé
| fullname = Edson Arantes do Nascimento<ref name="cert">{{cite web |title=Pelé |url=x}}</ref>
| birth_date = {{birth date|1940|10|23|df=y}}
}}"""


class CollectTest(unittest.TestCase):
    def test_reads_the_title_from_the_link(self):
        self.assertEqual(collect.linked_title("https://en.wikipedia.org/wiki/Pel%C3%A9"), "Pelé")
        self.assertEqual(collect.linked_title("https://en.wikipedia.org/wiki/Tim_(footballer)"), "Tim (footballer)")
        self.assertEqual(collect.linked_title("not available"), "")

    def test_a_title_in_the_csv_wins_over_the_link(self):
        source = sqlite3.connect(":memory:")
        self.addCleanup(source.close)
        source.execute("CREATE TABLE players (player_id TEXT, player_wikipedia_link TEXT, birth_date TEXT)")
        source.executemany("INSERT INTO players VALUES (?, ?, ?)", [
            ("P-1", "https://en.wikipedia.org/wiki/Zico", "1953-03-03"), ("P-2", "not available", "1950-01-01")])
        with tempfile.TemporaryDirectory() as tmp:
            ids = Path(tmp) / "ids.csv"
            ids.write_text(
                "player_id,fjelstul_id,wikipedia_title,wikidata_id\n10,P-1,,\n20,P-2,,\n30,,Kaku,\n40,P-1,Other,Q4\n50,P-2,,Q5\n", encoding="utf-8")
            self.assertEqual(collect.read_players(source, ids), {
                10: ("Zico", "1953-03-03", ""), 30: ("Kaku", "", ""), 40: ("Other", "1953-03-03", "Q4"), 50: ("", "1950-01-01", "Q5")})

    def test_follows_renames_and_redirects(self):
        find = collect.pages_by_title({
            "pages": [{"title": "Pelé", "pageid": 1}],
            "normalized": [{"from": "pele", "to": "Pele"}], "redirects": [{"from": "Pele", "to": "Pelé"}]})
        self.assertEqual(find("pele")["pageid"], 1)
        self.assertEqual(find("Nobody"), {})

    def test_reads_the_item_and_the_full_name(self):
        self.assertEqual(collect.read_page(page(PELE, "Q12897"), "1940-10-23"), (("Q12897", "Edson Arantes do Nascimento"), None))

    def test_rejects_a_page_that_is_not_the_players(self):
        self.assertEqual(collect.read_page(page(PELE), "1960-10-23"), (None, "born in 1940, not 1960"))
        self.assertIsNotNone(collect.read_page(page(PELE), "1938-10-23")[0])
        self.assertEqual(collect.read_page(page("{{Infobox given name|name=Juan}}"), "1940-10-23"), (None, "not the page of a person"))
        self.assertEqual(collect.read_page({"title": "Nobody", "missing": True}, ""), (None, "no such page"))

    def test_keeps_a_known_item_whatever_the_page(self):
        self.assertEqual(collect.read_page(page(PELE, "Q12897"), "1960-10-23", "Q12897"), (("Q12897", "Edson Arantes do Nascimento"), None))
        self.assertEqual(collect.read_page(page(PELE, "Q12897"), "1940-10-23", "Q5"), (("Q5", ""), None))
        self.assertEqual(collect.read_page({}, "", "Q5"), (("Q5", ""), None))

    def test_falls_back_to_a_birth_name_with_the_same_surname(self):
        def full_name(title, birth_name):
            return collect.full_name(f"| full_name = <!-- if different -->\n| birth_name = {birth_name}\n", title)

        self.assertEqual(full_name("Pelé", "Edson Arantes do Nascimento"), "Edson Arantes do Nascimento")
        self.assertEqual(full_name("Ana Silva (footballer)", "Ana Maria Silva"), "Ana Maria Silva")
        self.assertEqual(full_name("Ana Silva", "Ana Maria Costa"), "")

    def test_cleans_the_markup(self):
        for value, want in (
            ("Dorival Guidoni Júnior", "Dorival Guidoni Júnior"),
            ("Elano Blumer<ref>{{cite web |title=x", "Elano Blumer"),
            ("Ana<ref name=a/> Silva", "Ana Silva"),
            ("{{nowrap|Edson Arantes}} do [[Nascimento (name)|Nascimento]]", "Edson Arantes do Nascimento"),
            ("Ahn Jung-hwan (안정환)", "Ahn Jung-hwan"),
            ("Jo&atilde;o <!-- check --> Silva,", "João Silva"),
            ("John Smith | image = x.jpg", "John Smith"),
            ("Béla Dezső / Adalbert Deșu", ""),
            ("雷佳慧", ""),
            ("Linnea Andrea Quinones}}", "Linnea Andrea Quinones"),
        ):
            with self.subTest(value):
                self.assertEqual(collect.clean(value), want)


if __name__ == "__main__":
    unittest.main()
