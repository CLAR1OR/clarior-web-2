# Design-Wahl (Ruben, 24.12.2026)

## Wörtlich

> wir nehmen A, möchte aber den status seedling/budding/evergreen einfach als kleines symbol haben (größer werdender punkt?). last tended soll lieber last edited heißen

Quelle: Rubens Antwort im HUD-Thread zu Nachricht #437, als Kommentar auf Task t_4b944bd2 (24.12.2026, 11:59 UTC).

## Umsetzung im Mockup

- **Variante A "Terminal, lesbar"** (`css/a-terminal.css`) ist die Grundlage für P4. B und C bleiben nur als Stand der Wahl liegen und werden nicht weiter gepflegt.
- **Status als wachsender Punkt:** seedling kleiner Punkt, budding mittlerer, evergreen großer, alle in derselben Farbe (die Größe trägt die Bedeutung). Das Wort steht weiter im HTML (`<span class="item-status" title="evergreen">evergreen</span>`), wird per CSS nur optisch versteckt: Screenreader lesen es, Hover zeigt es als Tooltip.
- In den Listen (Startseite, notes, essays) steht der Punkt als eigene Spalte vor dem Titel. Im Artikel steht er in der Metazeile direkt hinter dem Typ.
- **"last tended" heißt jetzt "last edited".** Das gilt für jede sichtbare Stelle: Artikel-Metazeile (`span.note-edited`) und das `~`-Ereignis im Stream (`data-event="edited"`, Tooltip "edited"). Intern (State-Datei aus P2.3) darf es weiter `tended` heißen, sichtbar wird das Wort nirgends.
