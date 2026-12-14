# Historic flags

Flags of extinct countries, which FlagCDN does not have (`HISTORIC_FLAGS` in `src/lib/format.ts`).
All four come from Wikimedia Commons, unmodified, and are in the public domain (national flags
of states that no longer exist, below the threshold of originality).

| File      | Country                 | Commons file                                                                 |
|-----------|-------------------------|------------------------------------------------------------------------------|
| `URS.svg` | Soviet Union            | https://commons.wikimedia.org/wiki/File:Flag_of_the_Soviet_Union.svg         |
| `YUG.svg` | SFR Yugoslavia          | https://commons.wikimedia.org/wiki/File:Flag_of_Yugoslavia_(1946-1992).svg   |
| `TCH.svg` | Czechoslovakia          | https://commons.wikimedia.org/wiki/File:Flag_of_Czechoslovakia.svg           |
| `GDR.svg` | East Germany            | https://commons.wikimedia.org/wiki/File:Flag_of_East_Germany.svg             |

`<Flag>` draws them in a 3:2 box with `object-cover`, so the 2:1 ones (URS, YUG) lose a sliver at each side.
