# imposewright

Imposition planning for book printing: which page goes where on the press
sheet so that the sheets, once printed, folded, gathered and trimmed, read
in order.

Give it a job ticket saying how many pages the book has, its trimmed size,
how it is bound, how the sheets are folded and what they are printed on,
and it works out the signatures, the plates for both sides of every sheet,
the marks the press room and bindery need, and the cover.

## What it does

- **Folding.** The layout is found by folding the sheet, not looked up in a
  table, so any scheme a folder can make works: folios, quartos, octavos,
  sixteenmos, parallel folds, and either half laid over the other. The
  sixteen page result is the standard chart every print shop has on the
  wall.
- **Signatures.** Gathered work (perfect bound or sewn) and nested work
  (saddle stitched). A book that does not fill whole signatures can finish
  with smaller oddments, chosen to leave the fewest blank pages, and blanks
  can go at the end or just before the last page so a self cover still
  ends on the back.
- **Plates.** Sheetwise, work and turn, and work and tumble, with head,
  foot, face and spine trims, a milled spine for perfect binding, bleed,
  and the gripper edge kept clear. The back of every page registers with
  its front.
- **Creep.** Saddle stitched pages are moved towards the spine to make up
  for the sheets wrapped round them, worked out from the paper's caliper or
  given as a total.
- **Marks.** Crop marks where the guillotine cuts, dashed fold marks,
  the cut between two-up copies, collation marks that step down the spine,
  and the signature letter at the foot of each first page.
- **Fit.** Every scheme, method and way round the sheet, ranked by grain
  direction, pages a sheet and how much of the sheet ends up as book.
- **Cover.** The flat cover with its spine width from the text block,
  panels, bleed and hinge scores.
- **Page counts.** The nearest page counts that fill whole signatures, for
  the conversation with the publisher about losing or adding a few pages.
- **Paper.** Caliper from grammage and bulk, from pages per inch, or given
  in microns, mils or caliper points (a thousandth of an inch, not the
  typesetter's point).

## Command line

```
imposewright plan examples/monograph.json
imposewright plan -format json examples/monograph.json
imposewright plate -signature C -side back -o c-back.svg examples/monograph.json
imposewright fit -all examples/pocket-guide.json
imposewright cover examples/monograph.json
imposewright pages examples/monograph.json
imposewright schemes
```

Exit status is `0` when the command ran, `1` when the job cannot be done
as asked (the pages do not fit the sheet, say) and `2` for a mistake in
the command or the ticket. A ticket of `-` is read from standard input.

The job sheet that `plan` prints shows each signature's formes the way an
imposition chart does, a caret marking pages printed head down:

```
signature A, pages 1-16
  outer (back)
      5^   12^    9^    8^
      4    13    16     1
  inner (front)
      7^   10^   11^    6^
      2    15    14     3
```

## Job tickets

```json
{
  "title": "Drove Roads of the Southern Uplands",
  "pages": 312,
  "trim": "royal octavo",
  "binding": "perfect",
  "scheme": "octavo",
  "oddments": ["quarto", "folio"],
  "blanks": "end",
  "method": "work-and-tumble",
  "sheet": "720x1020mm",
  "grain": "long",
  "bleed": "3mm",
  "gripper": "12mm",
  "trims": {"head": "3mm", "foot": "4mm", "face": "3mm", "spine": "3mm"},
  "creep": "auto",
  "stock": {"name": "Holmen Book Cream 80", "grammage": 80, "bulk": 1.6},
  "cover": {"allowance": "0.5mm", "hinge": "6mm"}
}
```

Only `pages`, `trim` and `sheet` are required.

| Field | Meaning | Default |
| --- | --- | --- |
| `trim`, `sheet` | `210x297mm`, `8-1/2 x 11in`, `36p0x54p0`, or a name: `A4`, `SRA2 landscape`, `letter`, `royal octavo` | |
| `binding` | `perfect`, `sewn`, `saddle-stitch` | `perfect` |
| `scheme` | a name (`folio`, `quarto`, `octavo`, `16pp`, `sixteenmo`) or the grid and folds, such as `4x2 VHV` | `octavo` |
| `oddments` | smaller schemes the book may finish with | none |
| `blanks` | `end` or `before-last` | `end` |
| `method` | `sheetwise`, `work-and-turn`, `work-and-tumble` | `sheetwise` |
| `grain` | `long`, `short`, `width`, `height` | not checked |
| `bleed`, `gripper` | lengths | `3mm`, `10mm` |
| `trims` | head, foot, face and spine allowances | `3mm` each, spine `3mm` for perfect binding and `0` otherwise |
| `creep` | `auto`, `none`, or the total at the centre | `auto` |
| `stock` | `caliper`, `grammage` with `bulk`, or `ppi` | none |

Lengths are strings with a unit (`mm`, `cm`, `in`, `pt`, `pc`, or picas and
points as `12p6`) or plain numbers in millimetres. Fractions of an inch are
fine: `1/8in`, `5-1/2in`.

In a written scheme, `V` lays the right half over the left and `v` the
left over the right; `H` brings the top half down and `h` the bottom half
up. The last fold makes the spine, so it must be `V` or `v`.

## Development

```
go vet ./...
go test ./...
go test -coverpkg=./... ./...
go test ./tests/job -run '^$' -fuzz '^FuzzParse$' -fuzztime 30s
```

Go 1.23 or later, standard library only. The tests live in `tests/`, one
package for each package of the tool, with golden job sheets in
`tests/cli/testdata`; run `go test ./tests/cli -update` after a deliberate
change to the output.
