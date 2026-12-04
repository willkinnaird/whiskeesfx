# Aircraft drawings for the dot editor

Our own drawings, built from the dimensions published in the manufacturers' airport planning documents
(Airbus "Aircraft Characteristics – Airport and Maintenance Planning", Boeing D6-58325-7) and checked by overlaying
them on those documents' views. No manufacturer line work is used or shipped.

    python3 export.py ../../ui/planes      # writes <key>-side/front/top.svg and index.json

A profile picks its drawing with `drawing=<key>` in `[profile]` (e.g. `a320-sharklets-cfm`, `b738-ssw`).
The IAE nacelle is approximate: the Airbus manual only draws the CFM one.
