# Third-party material

## wowsims/exporter (WoWSims Exporter)

- Source: https://github.com/wowsims/exporter, commit `b27481ce3a3e1108803af1d9cf5cbfc8c441f7d8`
- Licence: MIT, Copyright (c) 2022 General Wrex

Reused or adapted:

| File here | From | What |
| --- | --- | --- |
| `Talents.lua` | `Flavors/Forever/Talents.lua` | Talent definition table copied unchanged (itself generated from `wowsims/forever@8298ab833f02`); talent reading and talent string logic adapted |
| `Talents.lua` | `Flavors/Forever/Flavor.lua` | Spec names and the spec detection rules, including the bear rule |
| `Json.lua` | `Core/Json.lua` | Array, null and key order rules, string escaping |
| `Collector.lua` | `ExportStructures/*.lua`, `Core/Professions.lua` | Race names and the Skyborne rule, realm lookup, slot order, bank container IDs, profession IDs |
| `adapters/wowsims.lua`, `adapters/mythicsim.lua` | `tools/test/snapshots/forever.txt` | Shape of the exported JSON |
| `Minimap.lua` | `Minimap.lua` | Button layout and placement |

Licence text:

```
MIT License

Copyright (c) 2022 General Wrex

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

```
