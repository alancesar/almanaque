# Stadium metadata

`stadiums.csv` has what FIFA does not say about the 214 stadiums of the World Cups
of 1930–2026: capacity, opening year, coordinates and photo. The admin loads it into
the `stadium_metadata` table (`backend/migrations/02_stadium_metadata.sql`).

Edit the file by hand, open the Estádios tab of the admin, press "Enviar CSV" and
choose it. The worker then downloads the photos that are new or changed. A row
replaces everything about its stadium, so an empty field clears that value; a
stadium that is not in the file does not change. One bad row refuses the whole file
and the message gives its line.

| Column | Holds |
|---|---|
| `stadium_id` | FIFA's ID |
| `stadium` | Name, city, country and years, only to find the row: it is not stored |
| `capacity`, `opened_year` | Numbers |
| `latitude`, `longitude` | Degrees, both or neither |
| `image_url` | The image, on `upload.wikimedia.org` or `thumb.wikimedia.org`. Thumbnails have fixed widths; the file uses 500 px |
| `source_url` | The page of the file, on `commons.wikimedia.org` or `en.wikipedia.org` |
| `author` | Empty only when the license asks for no credit |
| `license`, `license_url` | As Wikimedia names it ("CC BY-SA 4.0"), and its text; "Public domain" has none |

A row with `image_url` needs `source_url` and `license`. The page of the stadium
shows the author and the license below the photo, so take them from the page of the
file when a photo changes.

## Sources

Capacity and coordinates of 2014–2026 come from
[openfootball/worldcup](https://github.com/openfootball/worldcup) and the others from
[Wikidata](https://www.wikidata.org), as do the opening years. The photos are
from Wikimedia Commons, except four that only the English Wikipedia has, each under
its own free license.
