# Voorstel: updates voor VBNW Desktop en VHNW Mining-OS

Status: voorstel, 29 november 2026. Niets hiervan is gebouwd. Opgesteld op verzoek van Koen: veilig, een keuze tussen melden en niet melden, ook de updates van Linux zelf, en geen gegevens over de gebruiker.

## 1. Hoe kan een computer een update krijgen zonder dat de maker iets over jou weet?

Een update-controle is hetzelfde als het ophalen van een bestand op een website. De computer vraagt: "wat is de nieuwste versie?" en downloadt dan een klein bestand met een lijst. Staat er iets nieuws in, dan haalt hij dat op. De **computer** vergelijkt zelf wat hij heeft met wat er beschikbaar is. De server hoeft dus niet te weten wie er vraagt of wat die computer heeft.

Een vergelijking: een bibliotheek hangt een lijst van nieuwe boeken op het raam. Je loopt voorbij, leest de lijst en pakt een boek. De bibliotheek hoeft je naam niet te kennen.

Wat de server **wel** ziet bij zo'n verzoek: het IP-adres (zoals elke website die je bezoekt), het tijdstip en welk bestand er werd opgehaald. Dat is alles, tenzij de computer meer meestuurt.

Waarom Windows en veel andere systemen wél gegevens verzamelen: dat is een keuze van de maker en staat los van het updaten zelf. Een apparaat-ID, versielijsten, foutrapporten en gebruiksgegevens worden "erbij" meegestuurd (telemetrie) omdat het bedrijf er iets van wil leren. Een update werkt prima zonder.

Zo werkt het al bij Debian. Het updatesysteem (`apt`) haalt openbare lijsten en pakketten op van een mirror. Er is geen account en er wordt geen apparaat-ID meegestuurd. Debian kijkt niet mee wie je bent.

**Onze regel: een update-controle stuurt nooit een apparaat-ID, geen eigenaar, geen naam, geen mining-gegevens, en staat los van de rapportage aan hash.vbnw.nl.**

## 2. Twee soorten updates

| | Wat | Wie levert het | Hoe |
|---|---|---|---|
| **A. Linux zelf** | Beveiligingsupdates van Debian, de browser (Chromium), de kernel, het geluid, LibreOffice | Debian | `apt`, vanaf de openbare Debian-servers, met handtekeningen die `apt` zelf controleert |
| **B. Onze eigen onderdelen** | De agent, het bureaublad, de scripts, de startmenu-onderdelen | Wij | Een eigen, ondertekende pakketbron (zie 4) |

Beide gaan op dezelfde manier: zelfde instelling, zelfde knop, zelfde veiligheid.

## 3. De keuze die de gebruiker krijgt (Instellingen → Updates)

Drie standen, standaard de middelste:

1. **Automatisch** (alleen beveiligingsupdates): 's nachts, zonder te vragen. Nuttig voor een miner die onbeheerd draait. Is er een herstart nodig, dan wacht die tot jij hem kiest of tot een rustig tijdstip.
2. **Melden** (standaard): het apparaat controleert dagelijks en laat in de taakbalk een bolletje zien met "Updates beschikbaar". Jij kiest wanneer je installeert.
3. **Uit, geen melding**: er gaat **niets** over het netwerk. Alleen de knop "Nu controleren" doet iets. Voor wie nul verkeer wil.

Daaronder: de knoppen **Nu controleren** en **Installeren**, wat er beschikbaar is (bijvoorbeeld "Systeem: 14 updates, waarvan 3 voor de beveiliging. VBNW-onderdelen: 1.3 beschikbaar") en wat de laatste controle was. Staat de herstart open, dan zie je dat ook.

## 4. Veiligheid: hoe voorkomen we dat iemand een valse update stuurt?

Een update draait als beheerder (root) op de computer. Wie die kan sturen, beheert alle computers. Daarom:

- **Alles is ondertekend.** Debian-pakketten worden door `apt` gecontroleerd met de sleutels van Debian. Onze eigen pakketten ondertekenen we met **onze eigen sleutel**. De publieke helft zit in de ISO. Een update zonder juiste handtekening wordt geweigerd.
- **De ondertekensleutel staat nooit op de server.** Hij staat offline bij Koen (versleutelde stick of een apart apparaat) met een reservekopie op een tweede plek. Wordt de server gehackt, dan kan een aanvaller geen updates sturen die door computers worden vertrouwd.
- **Geen terugdraaien naar oude, onveilige versies.** Pakketten hebben versienummers; een oudere versie wordt niet als update geaccepteerd.
- **Alleen onze eigen dienst mag installeren.** Nu heeft de gewone gebruiker geen rechten om dat te doen, en dat blijft zo. Een aparte dienst (`vhnw-updater`, draait als root) doet het werk. De agent vraagt hem om te controleren of te installeren; de gebruiker en de browser kunnen dat niet zelf.
- **Controle na de update.** Na een update van onze onderdelen start de agent op en test zichzelf (draait het bureaublad, antwoordt de API). Lukt dat niet, dan zet de updater de vorige versie terug, die we bewaren.
- **Een testkanaal.** Eerst gaat een update naar onze eigen toestellen (Sony, N100, Dell), daarna naar iedereen. Dat zijn twee pakketbronnen: `test` en `stabiel`.
- **Herstart na kernelupdates.** We melden het en forceren het nooit.

## 5. Privacy in de praktijk

- Een eigen pakketbron (bijvoorbeeld `apt.vbnw.nl`) bestaat uit gewone bestanden op de webserver. Er is geen database en geen inlog.
- De server **bewaart geen toegangslogboeken** voor die map (of alleen met IP-adressen afgekapt en na een paar dagen gewist). We zetten dat expliciet in de serverconfiguratie en in de privacyverklaring.
- Geen cookies, geen herkenningsnummer in de verzoeken. `apt` meldt alleen zijn eigen versie (zoals "Debian APT-HTTP").
- Debian-updates halen we van **de openbare Debian-servers**. Daar geldt Debian's eigen beleid. Dat is bewust: dan hoeven wij niet te weten welke pakketten jij gebruikt, en hoeven wij geen Debian te kopiëren.
- Gevolg: **wij weten niet hoeveel apparaten welke versie draaien.** Dat is een bewuste keuze. Wil je dat ooit weten, dan kan dat alleen als de gebruiker het zelf aanzet (opt-in), nooit standaard.

## 6. Debian zelf: een belangrijk punt

De ISO's zijn gebouwd op **Debian 12 (bookworm)**. Volgens Debian is de gewone beveiligingsondersteuning daarvoor in juli 2026 gestopt en is die overgedragen aan het LTS-team, tot **30 juni 2028**. Debian 13 (trixie) bestaat sinds augustus 2025. Gevolgen:

- Updates voor bookworm komen nog tot medio 2028, dus de updatefunctie heeft nu al zin.
- LTS is wat beperkter. We moeten dus nagaan of de **browser** (Chromium) daarbij op tijd bijgewerkt blijft, want dat is het grootste risico.
- Een volgende stap is een **overstap naar Debian 13** (nieuwe ISO op trixie, en later een route voor bestaande installaties). Dat is een apart project en gaat niet mee in de updatefunctie.

## 7. Gefaseerd plan

1. **Fase 1, updates van Linux (Debian).** Een dienst `vhnw-updater` met het instellingenvenster uit paragraaf 3, de melding in de taakbalk, en "Nu controleren / Installeren". Geen eigen server nodig. Dit levert direct het meeste op, ook voor Chromium.
2. **Fase 2, eigen pakketbron.** De agent en het bureaublad als Debian-pakket, een ondertekende bron op de Strato-server, sleutelbeheer en een testkanaal.
3. **Fase 3, terugdraaien en controle** na een update, en het statusscherm.
4. **Fase 4 (los project): Debian 13.**

## 8. Beslissingen

Besloten door Koen op 29 november 2026:

1. **Standaardstand:** **Desktop = Melden. Mining = Automatisch** (alleen beveiligingsupdates; onbeheerd draaiende miners moeten zichzelf bijhouden). De gebruiker kan het altijd wijzigen in Instellingen → Updates.
2. **Sleutel: akkoord.** De ondertekensleutel staat alleen offline bij Koen, met een reservekopie op een tweede plek. (Open: wie, als iemand, een tweede kopie mag hebben.)

Nog open:

3. **Logboeken:** akkoord dat de update-server geen toegangslogboeken bewaart?
4. **Fase 1 eerst** (alleen Debian-updates) en eigen onderdelen daarna?
5. **Debian 13:** nu inplannen als eigen project, of eerst de updatefunctie af?
