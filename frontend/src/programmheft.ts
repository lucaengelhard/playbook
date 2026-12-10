import type { Component, Page, Play } from "./types";

function holeElement(id: string): HTMLElement {
    const element = document.getElementById(id);
    if (!element) {
        throw new Error("HTML-Element fehlt: " + id);
    }
    return element;
}

const ticketseite = holeElement("ticketseite");
const startseite = holeElement("startseite");
const inhaltsseite = holeElement("inhaltsseite");
const ladestatus = holeElement("status");
const karten = holeElement("karten");

let seiten: Page[] = [];
let heftGeladen = false;
// nummer der zuletzt geöffneten seite, damit man beim zurückgehen wieder bei der karte landet
let zuletztGeoeffnet = 0;

function zeigeAnsicht(ansicht: HTMLElement, fokus?: HTMLElement | null): void {
    ticketseite.hidden = true;
    startseite.hidden = true;
    inhaltsseite.hidden = true;
    ansicht.hidden = false;
    if (fokus) {
        fokus.focus({ preventScroll: true });
        fokus.scrollIntoView({ block: "center" });
        return;
    }
    const ueberschrift = ansicht.querySelector("h1");
    if (ueberschrift) {
        ueberschrift.focus({ preventScroll: true });
    }
    window.scrollTo(0, 0);
}

function erstelleBild(pfad: string): HTMLImageElement {
    const bild = document.createElement("img");
    bild.src = pfad;
    // TODO: eigener alt text fehlt noch im json (die beschreibung steht als text beim bild)
    bild.alt = "";
    return bild;
}

// text in absätze aufteilen (leerzeile = neuer absatz), leere absätze fliegen raus
function teileAbsaetze(text: string): string[] {
    return text
        .split(/\r?\n\s*\r?\n/)
        .map((absatz) => absatz.trim())
        .filter((absatz) => absatz !== "");
}

function fuelleText(text: string, inhalt: HTMLElement): void {
    inhalt.replaceChildren();
    for (const absatz of teileAbsaetze(text)) {
        const p = document.createElement("p");
        p.textContent = absatz;
        inhalt.appendChild(p);
    }
}

// einzelnes bild, die beschreibung (Content) kommt als bildunterschrift drunter
function erstelleAbbildung(bild: Component): HTMLElement {
    const abbildung = document.createElement("figure");
    abbildung.appendChild(erstelleBild(bild.Path || ""));
    const beschreibung = (bild.Content || "").trim();
    if (beschreibung) {
        const unterschrift = document.createElement("figcaption");
        unterschrift.textContent = beschreibung;
        abbildung.appendChild(unterschrift);
    }
    return abbildung;
}

// nur bilder die auch einen pfad haben
function galerieBilder(galerie: Component): Component[] {
    return (galerie.Images || []).filter((bild) => !!bild.Path && bild.Path.trim() !== "");
}

// leere komponenten (z.b. bild ohne pfad) werden gar nicht angezeigt
function hatInhalt(komponente: Component): boolean {
    if (komponente.Type === "RichText") {
        return teileAbsaetze(komponente.Content || "").length > 0;
    }
    if (komponente.Type === "Image") {
        return !!komponente.Path && komponente.Path.trim() !== "";
    }
    if (komponente.Type === "Gallery") {
        return galerieBilder(komponente).length > 0;
    }
    console.warn("Unbekannter Komponententyp:", komponente.Type);
    return false;
}

function sichtbareKomponenten(seite: Page): Component[] {
    return (seite.Components || []).filter(hatInhalt);
}

function erstelleGalerie(eintraege: Component[]): HTMLElement {
    const bilder = eintraege.map((bild) => bild.Path || "");
    const bildTexte = eintraege.map((bild) => (bild.Content || "").trim());

    const block = document.createElement("div");

    const galerie = document.createElement("div");
    galerie.className = "galerie";
    galerie.setAttribute("role", "region");
    galerie.setAttribute("aria-label", "Bildergalerie");

    for (const pfad of bilder) {
        const bild = erstelleBild(pfad);
        bild.loading = "lazy";
        const abbildung = document.createElement("figure");
        abbildung.appendChild(bild);
        galerie.appendChild(abbildung);
    }

    const rahmen = document.createElement("div");
    rahmen.className = "galerie-rahmen";

    // pfeile links/rechts
    const zurueck = document.createElement("button");
    zurueck.type = "button";
    zurueck.className = "galerie-pfeil links";
    zurueck.textContent = "‹";
    zurueck.setAttribute("aria-label", "Vorheriges Bild");

    const weiter = document.createElement("button");
    weiter.type = "button";
    weiter.className = "galerie-pfeil rechts";
    weiter.textContent = "›";
    weiter.setAttribute("aria-label", "Nächstes Bild");
    zurueck.hidden = bilder.length < 2;
    weiter.hidden = bilder.length < 2;

    // beschreibung vom aktuellen bild steht unter den punkten
    const textfeld = document.createElement("section");
    textfeld.className = "galerie-text";
    textfeld.setAttribute("aria-label", "Text zum Bild");

    // punkte unter der galerie
    const punkte = document.createElement("div");
    punkte.className = "galerie-punkte";
    punkte.setAttribute("aria-hidden", "true");
    punkte.hidden = bilder.length < 2;
    const dots: HTMLSpanElement[] = [];
    for (let i = 0; i < bilder.length; i++) {
        const punkt = document.createElement("span");
        punkte.appendChild(punkt);
        dots.push(punkt);
    }

    // für screenreader: "bild x von y"
    const position = document.createElement("p");
    position.className = "nur-screenreader";
    position.setAttribute("role", "status");

    let aktuellesBild = 0;
    let angezeigterText: string | undefined;

    function updateAnzeige(): void {
        zurueck.disabled = aktuellesBild === 0;
        weiter.disabled = aktuellesBild === bilder.length - 1;
        dots.forEach((punkt, index) => {
            punkt.className = index === aktuellesBild ? "galerie-punkt aktiv" : "galerie-punkt";
        });
        const positionstext = "Bild " + (aktuellesBild + 1) + " von " + bilder.length;
        if (position.textContent !== positionstext) {
            position.textContent = positionstext;
        }

        const bildText = bildTexte[aktuellesBild];
        // nur neu bauen wenn sich der text ändert
        if (bildText !== angezeigterText) {
            textfeld.hidden = !bildText;
            textfeld.replaceChildren();
            if (bildText) {
                fuelleText(bildText, textfeld);
            }
            angezeigterText = bildText;
        }
    }

    function geheZuBild(index: number): void {
        const ziel = Math.max(0, Math.min(index, bilder.length - 1));
        console.log("gehe zu bild", ziel);
        const reduziert = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
        galerie.scrollTo({ left: ziel * galerie.clientWidth, behavior: reduziert ? "auto" : "smooth" });
    }

    zurueck.addEventListener("click", () => geheZuBild(aktuellesBild - 1));
    weiter.addEventListener("click", () => geheZuBild(aktuellesBild + 1));

    // beim wischen aktuelles bild ausrechnen
    galerie.addEventListener("scroll", () => {
        if (galerie.clientWidth === 0) {
            return;
        }
        const index = Math.round(galerie.scrollLeft / galerie.clientWidth);
        aktuellesBild = Math.max(0, Math.min(index, bilder.length - 1));
        updateAnzeige();
    }, { passive: true });

    rahmen.append(galerie, zurueck, weiter);
    block.append(rahmen, punkte, position, textfeld);
    updateAnzeige();
    return block;
}

// komponente für die ganze seite (nach "mehr anzeigen")
function erstelleKomponente(komponente: Component): HTMLElement {
    if (komponente.Type === "RichText") {
        const text = document.createElement("div");
        fuelleText(komponente.Content || "", text);
        return text;
    }
    if (komponente.Type === "Image") {
        return erstelleAbbildung(komponente);
    }
    return erstelleGalerie(galerieBilder(komponente));
}

// vorschau auf der karte: nur die erste komponente, vom text nur der erste absatz,
// von der galerie das erste bild groß und zwei kleine.
// gibt zurück ob etwas weggelassen wurde (dann kommt "mehr anzeigen")
function fuelleVorschau(seite: Page, inhalt: HTMLElement): boolean {
    const komponenten = sichtbareKomponenten(seite);
    const erste = komponenten[0];
    if (!erste) {
        const hinweis = document.createElement("p");
        hinweis.textContent = "Hier gibt es noch keinen Inhalt.";
        inhalt.appendChild(hinweis);
        return false;
    }
    let gekuerzt = komponenten.length > 1;

    if (erste.Type === "RichText") {
        const absaetze = teileAbsaetze(erste.Content || "");
        const p = document.createElement("p");
        p.textContent = absaetze[0];
        inhalt.appendChild(p);
        if (absaetze.length > 1) {
            gekuerzt = true;
        }
    } else if (erste.Type === "Image") {
        inhalt.appendChild(erstelleAbbildung(erste));
    } else {
        const bilder = galerieBilder(erste);
        inhalt.appendChild(erstelleAbbildung(bilder[0]));
        const kleineBilder = bilder.slice(1, 3);
        if (kleineBilder.length > 0) {
            const raster = document.createElement("div");
            raster.className = "vorschau-raster";
            for (const bild of kleineBilder) {
                raster.appendChild(erstelleBild(bild.Path || ""));
            }
            inhalt.appendChild(raster);
        }
        // die ganze galerie (mit allen texten) gibt es nur auf der eigenen seite
        if (bilder.length > 1) {
            gekuerzt = true;
        }
    }
    return gekuerzt;
}

// falls eine seite keinen titel hat
function seitenTitel(seite: Page, nummer: number): string {
    if (seite.Title && seite.Title.trim()) {
        return seite.Title.trim();
    }
    return "Seite " + nummer;
}

function erstelleKarte(seite: Page, nummer: number): HTMLElement {
    const titel = seitenTitel(seite, nummer);
    const karte = document.createElement("section");
    karte.className = "karte";

    const ueberschrift = document.createElement("h2");
    ueberschrift.textContent = titel;

    const inhalt = document.createElement("div");
    inhalt.className = "karte-inhalt";

    if (fuelleVorschau(seite, inhalt)) {
        const mehr = document.createElement("a");
        mehr.className = "mehr-anzeigen";
        mehr.id = "mehr-" + nummer;
        mehr.href = "#seite-" + nummer;
        mehr.textContent = "Mehr anzeigen";
        // für screenreader dazusagen wovon, sonst heißen alle links gleich
        const wovon = document.createElement("span");
        wovon.className = "nur-screenreader";
        wovon.textContent = ": " + titel;
        mehr.appendChild(wovon);
        inhalt.appendChild(mehr);
    }

    karte.append(ueberschrift, inhalt);
    return karte;
}

function zeigeSeite(nummer: number): void {
    const seite = seiten[nummer - 1];
    holeElement("kapiteltitel").textContent = seitenTitel(seite, nummer);
    const inhalt = holeElement("kapitelinhalt");
    inhalt.replaceChildren();
    for (const komponente of sichtbareKomponenten(seite)) {
        inhalt.appendChild(erstelleKomponente(komponente));
    }
    if (inhalt.childElementCount === 0) {
        inhalt.textContent = "Auf dieser Seite gibt es noch keinen Inhalt.";
    }
    zuletztGeoeffnet = nummer;
    zeigeAnsicht(inhaltsseite);
}

// welche ansicht gezeigt wird steht in der adresse (#start, #seite-2, ...),
// so geht auch der zurück-knopf vom browser bzw. handy
function zeigeAusAdresse(): void {
    const adresse = location.hash;
    if (heftGeladen && adresse.startsWith("#seite-")) {
        const nummer = Number(adresse.slice("#seite-".length));
        if (seiten[nummer - 1]) {
            zeigeSeite(nummer);
            return;
        }
    }
    if (adresse === "#start" || adresse.startsWith("#seite-")) {
        // zurück zur karte, von der man gekommen ist
        let fokus: HTMLElement | null = null;
        if (zuletztGeoeffnet) {
            fokus = document.getElementById("mehr-" + zuletztGeoeffnet);
        }
        zuletztGeoeffnet = 0;
        zeigeAnsicht(startseite, fokus);
        return;
    }
    zeigeAnsicht(ticketseite);
}

window.addEventListener("hashchange", zeigeAusAdresse);
if (location.hash) {
    zeigeAusAdresse();
}

async function ladeHeft(): Promise<void> {
    try {
        const antwort = await fetch("./content.json");
        if (!antwort.ok) {
            throw new Error("HTTP-Fehler " + antwort.status);
        }

        // TODO: vielleicht doch noch prüfen ob das json passt
        const heft = await antwort.json() as Play;
        console.log("heft geladen:", heft);

        document.title = heft.Title + " – Digitales Programmheft";
        holeElement("stuecktitel").textContent = heft.Title;

        seiten = heft.Pages || [];
        karten.replaceChildren();
        seiten.forEach((seite, index) => {
            karten.appendChild(erstelleKarte(seite, index + 1));
        });
        if (seiten.length === 0) {
            karten.textContent = "Zu diesem Stück gibt es noch keine Inhalte.";
        }

        heftGeladen = true;
        ladestatus.hidden = true;
        // falls direkt eine seite aufgerufen wurde (z.b. neu laden auf #seite-2)
        if (location.hash.startsWith("#seite-")) {
            zeigeAusAdresse();
        }
    } catch (fehler) {
        ladestatus.hidden = false;
        ladestatus.textContent = "Das Programmheft konnte nicht geladen werden. Bitte laden Sie die Seite erneut.";
        console.error("Fehler beim Laden des Programmhefts:", fehler);
    }
}

ladeHeft();
