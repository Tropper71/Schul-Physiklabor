<p align="center"><img src="logo/banner.png" alt="Schul-Physiklabor: Experimentieren, Messen, Verstehen" width="100%"></p>

# Schul-Physiklabor

Virtuelles Physiklabor für den Physikunterricht der Klassen 7 bis 10, ausgerichtet am Rahmenlehrplan Sek I Berlin-Brandenburg.
Schaltungen werden in einer **Bauteilansicht** (realistische Bauteile und Messgeräte) oder in **Schaltzeichen nach DIN** aufgebaut und in Echtzeit simuliert.

**Die gesamte Anwendung ist eine einzige Datei: [`index.html`](index.html).** Sie läuft offline in jedem aktuellen Browser, ohne Installation.

## Inhalte

- **Stromkreise:** Reihen- und Parallelschaltung, Schalter, Wechselschaltung, Sicherung, FI-Schutzschalter und Schutzleiter
- **Messen:** Vielfachmessgeräte mit Winkelsteckern, Netzgerät, Oszilloskop, Messschreiber, Kennlinien (I-U), Messwerttabelle mit CSV-Export
- **Widerstand:** ohmsches Gesetz, Widerstandsgesetz (Material, Länge, Querschnitt), Temperaturabhängigkeit, Farbcode
- **Energie:** Leistung, Energiezähler, Wasserkocher mit Energieflussdiagramm, Energieübertragung mit Fernleitung
- **Elektrostatik:** Reibungselektrizität, Elektroskop, elektrisches Feld
- **Magnetismus und Induktion:** Dauermagnet, Kompass, Feldlinien, Elementarmagnete, Versuch von Ørsted, Elektromagnet, Leiterschaukel, Elektromotor, Induktion, Generator, Transformator
- **Chemische Wirkung:** Elektrolyse mit Faraday-Gesetz
- **Elektronik:** Diode, LED, Transistor, LDR, NTC, Kondensator, Logikgatter, Arduino Uno mit Blockprogrammierung
- **Unterricht:** 58 Beispielschaltungen, Aufgabenmodus mit automatischer Prüfung, Fehlersuche, integrierte Hilfe mit 17 Kapiteln

## Nutzung

| Weg | So geht's |
|---|---|
| Browser | `index.html` herunterladen und per Doppelklick öffnen (Windows, macOS, Linux) |
| Windows-Programm | Ordner [`windows/`](windows) bauen, siehe unten, oder fertige Version aus den Releases |
| Online | Mit GitHub Pages (Settings → Pages → Branch `main`, Ordner `/`) ist das Labor direkt unter der Pages-Adresse erreichbar |

Schaltungen lassen sich als `.json` exportieren und importieren, zum Beispiel um Aufgaben für die Klasse vorzubereiten.

## Arbeitsheft

Im Ordner [`arbeitsheft/`](arbeitsheft) liegen drei PDFs mit je 43 Seiten (39 Aufgaben, verlinktes Inhaltsverzeichnis):

| Datei | Inhalt |
|---|---|
| `Schul-Physiklabor_Arbeitsheft.pdf` | Farbig, Schaltungen in Bauteilansicht, Messgeräte ohne Messwerte |
| `Schul-Physiklabor_Arbeitsheft_SW.pdf` | Schwarz-weiß, Schaltungen in Schaltzeichen, für günstigen Druck |
| `Schul-Physiklabor_Loesungsheft.pdf` | Lösungen in roter Schrift, Abbildungen mit Messwerten |

## Windows-Version bauen

Voraussetzung: [Go](https://go.dev) ab Version 1.24.

```sh
cd windows
./build.sh
```

Das erzeugt `windows/Schul-Physiklabor.exe`. Das Programm enthält `index.html`, startet einen lokalen Server und öffnet das Labor in Microsoft Edge im App-Modus (ersatzweise Chrome oder Standardbrowser). Hinweise für Schulrechner stehen in [`windows/LIESMICH.txt`](windows/LIESMICH.txt).

## Logo

Symbol, Wortmarke (hell und dunkel) und das Titelbild `banner` liegen in [`logo/`](logo) als SVG und PNG.

## Lizenz

[CC0 1.0 Universal](LICENSE): frei verwendbar, auch ohne Namensnennung.
