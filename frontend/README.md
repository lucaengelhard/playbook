## Wo liegt was?

- `src/index.html`: Aufbau und CSS der Oberfläche.
- `src/programmheft.ts`: TypeScript-Logik zum Laden und Anzeigen
  der Inhalte sowie für die Navigation.
- `src/assets/`: Platz für feste Bilder und Symbole der Vorlage.
- `src/types.ts`: Typen für `content.json` (passend zu `Play`, `Page`
  und `Component` in `editor.go`).
- `testdaten/content.json`: Beispielinhalte zum lokalen Testen.
- `testdaten/media/`: Bilder des Testhefts (wie `media/` beim Backend).
- `tsconfig.json`: Einstellungen für die TypeScript-Prüfung.
- `dist/`: HTML- und JavaScript-Ausgabe für die spätere Veröffentlichung.

## Wo Änderungen machen?

Oberfläche und Gestaltung in `src/index.html` ändern.
Programmlogik in `src/programmheft.ts` bearbeiten.
Beispielinhalte unter `testdaten/` anpassen.

Die Dateien in `dist/` nicht direkt bearbeiten.

## Aufbau von content.json

Ein Stück (`Title`) besteht aus Seiten (`Pages`), jede Seite aus
Komponenten (`Components`):

- `RichText`: Text in `Content`, eine Leerzeile beginnt einen neuen Absatz.
- `Image`: Bild in `Path`, Beschreibung in `Content` (wird als
  Bildunterschrift angezeigt).
- `Gallery`: Liste von `Image`-Komponenten in `Images`.
- `Audio` / `Video`: Datei in `Path`, Beschreibung in `Content` (wie beim
  Bild). Angezeigt mit der Abspielleiste vom Browser. Kann der Browser die
  Datei nicht abspielen oder fehlt sie, steht dort ein Hinweis. Am
  sichersten sind `.mp3`/`.m4a` für Audio und `.mp4` für Video.

### Links und Hervorhebungen im Text (wie Markdown)

| Im Text                        | Ergebnis                                   |
| ------------------------------ | ------------------------------------------ |
| `[Elisabeth](#besetzung)`      | Link auf die Seite mit dem Titel „Besetzung“ |
| `[mehr](#über-das-stück)`      | Seitentitel klein, Leerzeichen als `-`     |
| `[zurück](#start)`             | Link auf die Startseite                    |
| `[Tickets](https://…)`         | Link auf eine Webseite (neuer Tab)         |
| `**fett**`, `*kursiv*`         | **fett**, *kursiv*                         |

Links auf Seiten, die es nicht gibt, und andere Ziele (z. B. `javascript:`)
werden nur als normaler Text angezeigt.

## Ablauf im Programmheft

1. Ticketseite (fest in `index.html`, nicht aus dem JSON): Ticket und Animation.
2. Startseite (`#start`): Titel des Stücks, darunter der Inhalt der ersten
   Seite aus dem JSON (z. B. Bild und Fließtext).
3. Alle weiteren Seiten erreicht man über Links im Text (`#besetzung`, …).
   Von dort führt „Startseite“ oben links zurück.

Eine Seite, auf die kein Link zeigt, ist im Programmheft nicht erreichbar.

Die aktuelle Ansicht steht in der Adresse hinter dem `#`, deshalb
funktioniert auch die Zurück-Taste von Browser und Handy.

## Bauen und lokal testen

Voraussetzung ist ein TypeScript-Compiler (`tsc`) auf `PATH`. Vom
Projekt-Stammverzeichnis aus:

- `go generate ./...` übersetzt das Frontend und aktualisiert `frontend/dist`.
- `go run ./cmd/buildfrontend -preview` aktualisiert zusätzlich
  `frontend/vorschau/` mit den Testdaten.

Der Go-Build-Helfer funktioniert unter Windows, macOS und Linux; PowerShell
wird nicht benötigt. Das Go-Programm bindet `frontend/dist` beim Kompilieren
ein, daher `go generate ./...` vor `go build` ausführen.

Das Frontend lädt `content.json` und die Bilder aus demselben Ordner
wie `index.html`. Zum Testen den Ordner mit Live Server öffnen
(nicht per Doppelklick, über `file://` funktioniert `fetch` nicht).

Nur Typen prüfen, ohne etwas zu erzeugen: `tsc -p frontend/tsconfig.json`

