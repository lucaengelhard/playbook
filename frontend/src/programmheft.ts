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
const startinhalt = holeElement("startinhalt");

let seiten: Page[] = [];
let heftGeladen = false;
// zuletzt angeklickter link auf der startseite, damit man beim zurückgehen wieder dort landet
let letzterLink: HTMLElement | null = null;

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

// falls eine seite keinen titel hat
function seitenTitel(seite: Page, nummer: number): string {
    if (seite.Title && seite.Title.trim()) {
        return seite.Title.trim();
    }
    return "Seite " + nummer;
}

// aus einem seitentitel eine adresse machen: "Über das Stück" -> "über-das-stück"
function alsAdresse(text: string): string {
    return text.trim().toLowerCase().replace(/\s+/g, "-");
}

// sucht die seite zu einer adresse, -1 wenn es sie nicht gibt
function findeSeite(adresse: string): number {
    const gesucht = alsAdresse(adresse);
    return seiten.findIndex((seite, index) => alsAdresse(seitenTitel(seite, index + 1)) === gesucht);
}

// link aus [text](ziel). erlaubt sind nur seiten aus dem heft (#...) und webseiten (https://...)
function erstelleLink(text: string, ziel: string): Node {
    ziel = ziel.trim();
    if (ziel.startsWith("#")) {
        const adresse = alsAdresse(ziel.slice(1));
        if (adresse === "start" || findeSeite(adresse) >= 0) {
            const link = document.createElement("a");
            link.className = "textlink";
            link.href = "#" + adresse;
            link.textContent = text;
            return link;
        }
    } else if (/^https?:\/\//i.test(ziel)) {
        const link = document.createElement("a");
        link.className = "textlink";
        link.href = ziel;
        link.target = "_blank";
        link.rel = "noopener noreferrer";
        link.textContent = text;
        const hinweis = document.createElement("span");
        hinweis.className = "nur-screenreader";
        hinweis.textContent = " (öffnet in neuem Tab)";
        link.appendChild(hinweis);
        return link;
    }
    // seite gibt es nicht oder ziel ist nicht erlaubt (z.b. javascript:), dann nur der text
    console.warn("Link wird nur als Text angezeigt, Ziel unbekannt oder nicht erlaubt:", ziel);
    return document.createTextNode(text);
}

// kleiner teil von markdown: [text](ziel), **fett** und *kursiv*
const markdown = /\[([^\]]+)\]\(([^)]+)\)|\*\*(.+?)\*\*|\*(.+?)\*/g;

// text mit markdown in ein element schreiben. alles wird als text eingefügt, nie als html
function fuelleZeile(text: string, element: HTMLElement): void {
    let position = 0;
    for (const treffer of text.matchAll(markdown)) {
        const anfang = treffer.index ?? 0;
        element.append(text.slice(position, anfang));
        if (treffer[1] !== undefined) {
            element.append(erstelleLink(treffer[1], treffer[2]));
        } else if (treffer[3] !== undefined) {
            const fett = document.createElement("strong");
            fett.textContent = treffer[3];
            element.append(fett);
        } else {
            const kursiv = document.createElement("em");
            kursiv.textContent = treffer[4];
            element.append(kursiv);
        }
        position = anfang + treffer[0].length;
    }
    element.append(text.slice(position));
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
        fuelleZeile(absatz, p);
        inhalt.appendChild(p);
    }
}

// die beschreibung (Content) kommt als unterschrift unter bild, audio oder video
function fuegeBeschreibungHinzu(abbildung: HTMLElement, text: string | undefined): void {
    const beschreibung = (text || "").trim();
    if (beschreibung) {
        const unterschrift = document.createElement("figcaption");
        fuelleZeile(beschreibung, unterschrift);
        abbildung.appendChild(unterschrift);
    }
}

// einzelnes bild
function erstelleAbbildung(bild: Component): HTMLElement {
    const abbildung = document.createElement("figure");
    abbildung.appendChild(erstelleBild(bild.Path || ""));
    fuegeBeschreibungHinzu(abbildung, bild.Content);
    return abbildung;
}

// audio oder video mit der abspielleiste vom browser
function erstelleMedium(medium: Component): HTMLElement {
    const abbildung = document.createElement("figure");
    const player = document.createElement(medium.Type === "Video" ? "video" : "audio");
    // falls der browser die datei nicht kann (z.b. .ogg auf älteren iphones), hinweis statt leerer leiste
    player.addEventListener(
        "error",
        () => {
            const hinweis = document.createElement("p");
            hinweis.className = "medium-fehler";
            hinweis.textContent = "Diese Datei kann in diesem Browser leider nicht abgespielt werden.";
            player.replaceWith(hinweis);
        },
        { once: true },
    );
    player.controls = true;
    // erst beim abspielen die ganze datei laden
    player.preload = "metadata";
    if (player instanceof HTMLVideoElement) {
        // auf dem iphone nicht sofort im vollbild
        player.playsInline = true;
        // TODO: untertitel fehlen noch im json
    }
    player.src = medium.Path || "";
    abbildung.appendChild(player);
    fuegeBeschreibungHinzu(abbildung, medium.Content);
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
    if (komponente.Type === "Image" || komponente.Type === "Audio" || komponente.Type === "Video") {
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

function erstelleKomponente(komponente: Component): HTMLElement {
    if (komponente.Type === "RichText") {
        const text = document.createElement("div");
        fuelleText(komponente.Content || "", text);
        return text;
    }
    if (komponente.Type === "Image") {
        return erstelleAbbildung(komponente);
    }
    if (komponente.Type === "Audio" || komponente.Type === "Video") {
        return erstelleMedium(komponente);
    }
    return erstelleGalerie(galerieBilder(komponente));
}

// alle bausteine einer seite der reihe nach einbauen
function fuelleSeite(seite: Page, inhalt: HTMLElement): void {
    inhalt.replaceChildren();
    for (const komponente of sichtbareKomponenten(seite)) {
        inhalt.appendChild(erstelleKomponente(komponente));
    }
    if (inhalt.childElementCount === 0) {
        inhalt.textContent = "Hier gibt es noch keinen Inhalt.";
    }
}

function zeigeSeite(index: number): void {
    const seite = seiten[index];
    holeElement("kapiteltitel").textContent = seitenTitel(seite, index + 1);
    fuelleSeite(seite, holeElement("kapitelinhalt"));
    zeigeAnsicht(inhaltsseite);
}

// welche ansicht gezeigt wird steht in der adresse hinter dem # (#start, #besetzung, ...),
// so geht auch der zurück-knopf vom browser bzw. handy
function zeigeAusAdresse(): void {
    let adresse = location.hash.slice(1);
    try {
        // umlaute stehen in der adresse als %C3%BC usw.
        adresse = decodeURIComponent(adresse);
    } catch {
        // kaputte adresse, dann so lassen wie sie ist
    }
    adresse = alsAdresse(adresse);
    if (adresse === "") {
        zeigeAnsicht(ticketseite);
        return;
    }
    // die erste seite steht schon auf der startseite, deshalb erst ab index 1
    if (heftGeladen) {
        const index = findeSeite(adresse);
        if (index > 0) {
            zeigeSeite(index);
            return;
        }
    }
    // #start, die erste seite, eine unbekannte adresse oder das heft lädt noch
    let fokus: HTMLElement | null = null;
    if (letzterLink && startseite.contains(letzterLink)) {
        fokus = letzterLink;
    }
    zeigeAnsicht(startseite, fokus);
}

// merken welcher link auf der startseite zuletzt angeklickt wurde
document.addEventListener("click", (ereignis) => {
    if (ereignis.target instanceof Element) {
        const link = ereignis.target.closest("a");
        if (link && startseite.contains(link)) {
            letzterLink = link;
        }
    }
});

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

        // erste seite kommt direkt auf die startseite, die anderen erreicht man über links im text
        seiten = heft.Pages || [];
        if (seiten.length > 0) {
            fuelleSeite(seiten[0], startinhalt);
        } else {
            startinhalt.textContent = "Zu diesem Stück gibt es noch keine Inhalte.";
        }

        heftGeladen = true;
        ladestatus.hidden = true;
        // falls direkt eine unterseite aufgerufen wurde (z.b. neu laden auf #besetzung)
        if (location.hash && location.hash !== "#start") {
            zeigeAusAdresse();
        }
    } catch (fehler) {
        ladestatus.hidden = false;
        ladestatus.textContent = "Das Programmheft konnte nicht geladen werden. Bitte laden Sie die Seite erneut.";
        console.error("Fehler beim Laden des Programmhefts:", fehler);
    }
}

ladeHeft();
