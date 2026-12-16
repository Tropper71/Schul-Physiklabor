<p align="center"><img src="logo/banner.png" alt="Schul-Physiklabor: Experimentieren, Messen, Verstehen" width="100%"></p>

# Schul-Physiklabor

**Idee & Inhalte - Ralf Gehrke**

Virtuelles Physiklabor für den Physikunterricht der Klassen 7 bis 10, ausgerichtet am Rahmenlehrplan Sek I Berlin-Brandenburg.
Schaltungen werden in einer **Bauteilansicht** (realistische Bauteile und Messgeräte) oder in **Schaltzeichen nach DIN** aufgebaut und in Echtzeit simuliert.

**Die gesamte Anwendung ist eine einzige Datei: [`index.html`](index.html).** Sie läuft offline in jedem aktuellen Browser, ohne Installation.

## Online starten

<img src="logo/qr-online.svg" alt="QR-Code zur Online-Version" width="140" align="right">

**[tropper71.github.io/Schul-Physiklabor](https://tropper71.github.io/Schul-Physiklabor/)**  
Kurzlink: **[tinyurl.com/Schul-Physiklabor](https://tinyurl.com/Schul-Physiklabor)**

Direkt im Browser, ohne Download. Mit Handy oder Tablet den QR-Code scannen. Die Online-Version ist immer die neueste.
<br clear="right">

## Inhalte

- **Stromkreise:** Reihen- und Parallelschaltung, Schalter, Wechselschaltung, Sicherung, FI-Schutzschalter und Schutzleiter
- **Messen:** Vielfachmessgeräte mit Winkelsteckern, Netzgerät, Oszilloskop, Messschreiber, Kennlinien (I-U), Messwerttabelle mit CSV-Export
- **Widerstand:** ohmsches Gesetz, Widerstandsgesetz (Material, Länge, Querschnitt), Temperaturabhängigkeit, Farbcode
- **Energie:** Leistung, Energiezähler, Wasserkocher mit Energieflussdiagramm, Energieübertragung mit Fernleitung
- **Elektrostatik:** Reibungselektrizität, Elektroskop, elektrisches Feld
- **Magnetismus und Induktion:** Dauermagnet, Kompass, Feldlinien, Elementarmagnete, Versuch von Ørsted, Elektromagnet, Leiterschaukel, Elektromotor, Induktion, Generator, Transformator
- **Chemische Wirkung:** Elektrolyse mit Faraday-Gesetz
- **Elektronik:** Diode, LED, Transistor, LDR, NTC, Kondensator, Logikgatter, Arduino Uno mit Blockprogrammierung
- **Unterricht:** 59 Beispielschaltungen, Aufgabenmodus mit automatischer Prüfung, Fehlersuche, integrierte Hilfe mit 17 Kapiteln

## Download

Alles liegt im Ordner [`download/`](download). Wähle, was zu dir passt:

| Datei | Für wen | So geht's |
|---|---|---|
| [`Schul-Physiklabor-Windows.zip`](download/Schul-Physiklabor-Windows.zip) | Windows 10 und 11 | Zip entpacken, `Schul-Physiklabor.exe` doppelklicken. Mit Anleitung (LIESMICH.txt), keine Installation nötig. |
| [`Schul-Physiklabor.exe`](download/Schul-Physiklabor.exe) | Windows 10 und 11 | Nur das Programm, ohne Zip. Herunterladen und doppelklicken. |
| [`Schul-Physiklabor.html`](download/Schul-Physiklabor.html) | jeder Computer und jedes Tablet mit aktuellem Browser | Herunterladen und per Doppelklick im Browser öffnen. Läuft offline. |
| [`Schul-Physiklabor_Handbuch.pdf`](download/Schul-Physiklabor_Handbuch.pdf) | alle | Ausführliches Handbuch mit 64 Seiten und klickbarer Navigationsleiste, verständlich auch für Schülerinnen und Schüler |

Windows-SmartScreen kann beim ersten Start der .exe warnen, weil sie nicht digital signiert ist: „Weitere Informationen“ → „Trotzdem ausführen“.

**Online nutzen:** Mit GitHub Pages (Settings → Pages → Branch `main`, Ordner `/`) ist das Labor direkt unter der Pages-Adresse erreichbar, ohne Download.

Schaltungen lassen sich als `.json` exportieren und importieren, zum Beispiel um Aufgaben für die Klasse vorzubereiten.

## Handbuch

[`Schul-Physiklabor_Handbuch.pdf`](download/Schul-Physiklabor_Handbuch.pdf) erklärt in 20 Kapiteln alle Funktionen mit Bildschirmfotos: Programm starten, Bildschirm, erste Schaltung, Bauteile bearbeiten, Ansichten, Messen, Messwerte auswerten, Aufgaben und Fehlersuche, Farbcode, Speichern, Physik mit dem Labor, Elektronik, Arduino, Sicherheit, Problemlösungen, Bauteil-Lexikon (alle 81 Bauteile), Beispielschaltungen (alle 59), Fachbegriffe und Hinweise für Lehrkräfte. Jede Seite hat links eine Navigationsleiste zum Anklicken.

## Arbeitsheft

Im Ordner [`arbeitsheft/`](arbeitsheft) liegen drei PDFs mit je 44 Seiten (40 Aufgaben, verlinktes Inhaltsverzeichnis):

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

## Neue Version veröffentlichen

Die Versionsnummer steht in der Datei [`VERSION`](VERSION). Wird sie auf `main` geändert (zum Beispiel auf `1.1`), baut GitHub Actions automatisch das Windows-Programm und legt unter **Releases** die Version `v1.1` an, mit Zip, .exe, .html, Handbuch und Arbeitsheften.

## Lizenz

[CC0 1.0 Universal](LICENSE): frei verwendbar, auch ohne Namensnennung.

Idee & Inhalte - Ralf Gehrke
