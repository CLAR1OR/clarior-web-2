# P3 Design-Mockups: rubenheller.com

**Gewählt: Variante A** mit zwei Änderungen, siehe `CHOICE.md` (Status als wachsender Punkt, "last edited" statt "last tended"). HTML, `css/a-terminal.css` und die `a-*`-Screenshots sind auf diesem Stand. B und C sind Stand der Wahl und werden nicht weiter gepflegt (ihre Screenshots zeigen noch die alte Struktur).

Drei Varianten, **ein** HTML. Alle Seiten nutzen dieselben Dateien und Klassennamen, die Varianten unterscheiden sich nur im Stylesheet (`css/a-terminal.css`, `css/b-garden.css`, `css/c-paper.css`). P4 setzt das gewählte Stylesheet ein und bringt die Templates auf diese Struktur.

## Ansehen

```sh
bash mockups/fetch-fonts.sh          # einmalig, Fonts nach mockups/fonts/ (git-ignoriert)
cd mockups && python3 -m http.server 8121
```

- `index.html?v=a` Startseite (Intro + Stream + Essays/Notes), `essays.html`, `notes.html` Listen, `note.html` Artikel ("emotions as predictive processes").
- `?v=a|b|c` wählt die Variante, unten rechts ein Umschalter (Tasten `1` `2` `3`), `?shot=1` blendet ihn aus.
- `mockup.js` ist nur Mockup-Hilfe (Umschalter, Hinweis bei nicht gebauten Links) und gehört **nicht** in P4.
- Keine Fremd-Requests (im Browser geprüft: 0 externe Ressourcen auf allen Seiten).

## Variante A: Terminal, lesbar

**Haltung:** Der heutige clarior-Look, aber zum Lesen gebaut.

- Layout: eine Spalte links, Randnotizen rechts ab 1100 px; Stream als ausgerichtete Tabelle wie `ls -l`.
- Typo: JetBrains Mono für Navigation, Überschriften, Metadaten; IBM Plex Sans 18 px für Fließtext, gemessen 66 Zeichen pro Zeile.
- Farbe: Schwarz, Grautöne, Grün für `+`/Links/aktiv, Bernstein für `~`.
- Status (nach der Wahl): grüner Punkt, der mit dem Reifegrad wächst (seedling 0,3 rem, budding 0,5 rem, evergreen 0,72 rem). In Listen als Spalte vor dem Titel, im Artikel hinter dem Typ. Das Wort bleibt im HTML (Screenreader, `title`-Tooltip), nur optisch versteckt.
- Stärken: ruhig, schnell erfassbar, nah an der heutigen Seite. Schwächen: wirkt technisch, wenig Wärme.

## Variante B: Garden

**Haltung:** Nah an beathagenlocher.com: Stream und Index nebeneinander, Typ-Farben.

- Layout: breiter Rahmen; Startseite zweispaltig ab 1000 px (Stream links, Essays/Notes rechts); Artikel mittig mit Rand.
- Typo: Fira Sans (Titel in Light, groß), Daten in Fira Code.
- Farbe: Dunkelgrau `#27272a`; note grün, essay orange; `~` und Daten blau; Status mit Punkt **und** Text.
- Stärken: zeigt am meisten auf einen Blick, wirkt wie ein Garten. Schwächen: am meisten Farbe und Elemente, am wenigsten eigen (Kopie-Nähe zu Beat).

## Variante C: Papier

**Haltung:** Eine gedruckte Seite: hell, Serif, fast farblos.

- Layout: schmale Spalte, Kopf wie ein Briefkopf; Stream als datiertes Register (Datum zuerst).
- Typo: Source Serif 4 überall, Metadaten kursiv, Labels in gesperrten Versalien, 63 Zeichen pro Zeile.
- Farbe: Papierweiß `#fbf8f2`, Tinte; Ochsenblut nur für `~`, Fußnotenzahlen und Hover.
- Stärken: am ruhigsten, bestes Lesegefühl für lange Essays. Schwächen: Typen und Status treten kaum hervor; hell statt dunkel (Bruch mit heute).

## Beispieldaten (nicht echt)

Texte, Titel, Blurbs, Daten, Typen und Lesezeiten sind echt (aus `content/`, Typen nach P1.4, Lesezeit = Wörter/220). Weil es noch keinen State (P2.3) und keine Wikilinks gibt, sind diese Werte nur zur Ansicht gesetzt:

- `~`-Ereignisse: emotions as predictive processes am 2026-12-20, how calibrated are you? am 2026-12-12 (daher auch "last edited" im Artikel und die Sortierung der Listen).
- Status: on making decisions = budding, nothing new under the sun = seedling (alle anderen evergreen wie in P1.4).
- Backlinks am Artikel: other minds are weird und teaching BJJ to kids verlinken in Wirklichkeit nicht auf den Artikel; die Ausschnitte sind echte Absätze aus diesen Notes.
- Intro der Startseite = Text aus `about.md`, bis es eine `home.md` gibt.

## HTML-Vertrag für P4

- Seite: `body.page-home|page-list|page-note` > `header.site-header` (`a.brand` "ruben", `nav.site-nav` mit `aria-current="page"`), `main.site-main`, `footer.site-footer`.
- Status überall als `<span class="item-status" title="{status}">{status}</span>`; Größe des Punkts kommt aus `[data-status]` am Eltern-Element.
- Stream: `section.stream` > `h2.section-title` (+ `span.count`) > `ol.stream-list` > `li.stream-item[data-type][data-event=new|edited]` mit `span.ev` (`title="new|edited"`), `a.item-title`, `span.item-type`, `span.item-read`, `time.item-date`.
- Startseite-Index: `div.home-index` > `section.index-block[data-type]` > `ul.index-list` > `li.index-item[data-type][data-status]` (`span.item-status` zuerst, dann `a.item-title`, `time.item-date`), `a.more`.
- Liste: `header.page-header` > `h1.page-title` (+ `span.count`); `ul.note-list` > `li.note-item[data-type][data-status]` mit `span.item-status` (zuerst), `a.item-title`, `p.item-blurb`, `p.item-meta` (`span.item-read`, `time.item-date`, `span.item-tags` > `a.tag`).
- Artikel: `article.note[data-type][data-status][lang]` > `header.note-header` (`h1.note-title`, `p.note-meta` mit `span.item-type`, `span.item-status`, `span.note-started` "started …", `span.note-edited` "last edited …", `span.item-read`), `div.note-body`, `section.backlinks` > `ul.backlink-list` > `li.backlink` (`a.item-title`, `p.backlink-excerpt`).
- Randnotizen wie P5.2: `<span class="sidenote" role="note">` direkt nach `<sup id="fnref:N">`, Fußnotenliste `div.footnotes` bleibt; Nummern per CSS-Counter. Kein JavaScript.
- Fonts: Zeilen der gewählten Variante aus `fetch-fonts.sh` nach `scripts/fetch-assets.sh` übernehmen, Pfade in den `@font-face` auf `/static/vendor/fonts/` ändern.

## Screenshots (`shots/`)

`{a,b,c}-{home,list}-{1280,390}.png` ganze Seite (list = `essays.html`); `{a,b,c}-note-{1280,390}.png` Artikelanfang, `{a,b,c}-note-end-{1280,390}.png` Artikelende mit Randnotizen bzw. Fußnoten und Backlinks. Desktop 1280×900 @1x, Mobil 390×844 @2x.
