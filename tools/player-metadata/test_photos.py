import unittest

import collect_photos


def page(repository="shared", **fields):
    return {"imagerepository": repository, "imageinfo": [{
        "thumburl": "https://thumb.wikimedia.org/a/500px-A_b.jpg?utm_source=x",
        "extmetadata": {key: {"value": value} for key, value in fields.items()}}]}


class CollectPhotosTest(unittest.TestCase):
    def test_prefers_the_preferred_image(self):
        def claim(file, rank):
            return {"rank": rank, "mainsnak": {"datavalue": {"value": file}}}

        claims = [claim("old.jpg", "deprecated"), claim("a.jpg", "normal"), claim("b.jpg", "preferred")]
        self.assertEqual(collect_photos.image({"claims": {"P18": claims}}), "b.jpg")
        self.assertEqual(collect_photos.image({"claims": {"P18": claims[:1] + [{"rank": "normal", "mainsnak": {"snaktype": "somevalue"}}]}}), "")

    def test_reads_the_photo_and_its_credit(self):
        self.assertEqual(collect_photos.read_photo("A b.jpg", page(
            Artist='<a href="//commons">Harry Pot</a>', LicenseShortName="CC BY-SA 4.0", LicenseUrl="https://cc/by-sa")), ((
                "https://thumb.wikimedia.org/a/500px-A_b.jpg", "https://commons.wikimedia.org/wiki/File:A_b.jpg",
                "Harry Pot", "CC BY-SA 4.0", "https://cc/by-sa"), None))

    def test_leaves_out_what_cannot_be_credited_or_is_not_free(self):
        for want, answer in [
            ("no author to credit", page(LicenseShortName="CC BY 2.0")),
            ("not under a free license", page("local", Artist="A", LicenseShortName="Fair use")),
            ("not under a free license", page(Artist="A")),
            ("no such file", {"missing": True}),
        ]:
            self.assertEqual(collect_photos.read_photo("A.jpg", answer), (None, want))

        self.assertEqual(collect_photos.read_photo("A.jpg", page(LicenseShortName="Public domain"))[0][2], "")

    def test_cleans_the_author(self):
        for want, fields in [
            ("", {"Artist": 'Unknown author<span style="display: none;">Unknown author</span>'}),
            ("Trick1s", {"Artist": "No machine-readable author provided. Trick1s assumed (based on copyright claims)."}),
            ("Ollywozere", {"Artist": '<a href="x">Ollywozere</a> (<a href="y">talk</a>)'}),
            ("Mehr News Agency", {"Artist": "Someone", "Attribution": "Mehr News Agency"}),
            ("a " * 99 + "a…", {"Artist": "a " * 200}),
        ]:
            self.assertEqual(collect_photos.author(fields), want)

    def test_drops_files_shared_by_two_players(self):
        files = {1: "team.jpg", 2: "team.jpg", 3: "valdes.jpg", 4: "valdes.jpg", 5: "wide.jpg", 6: "ok.jpg"}
        items = {1: "Q1", 2: "Q2", 3: "Q3", 4: "Q3", 5: "Q5", 6: "Q6"}
        self.assertEqual(collect_photos.of_one_player(files, items, {"wide.jpg"}), {3: "valdes.jpg", 4: "valdes.jpg", 6: "ok.jpg"})


if __name__ == "__main__":
    unittest.main()
