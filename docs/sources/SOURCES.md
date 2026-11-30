# Sources des paramètres : agent cétacé (îles Canaries)

Dans le code, chaque valeur porte une étiquette :
- **[S#]** : la valeur vient de la source n° # ci-dessous, ou en est calculée directement ;
- **[H]** : c'est une hypothèse de modélisation à tester.

---

## 1. Tableau de synthèse

| Paramètre | Cachalot | Baleine à bec de Cuvier | Globicéphale tropical | Rorqual de Bryde |
|---|---|---|---|---|
| Longueur moyenne (m) | 10,7 [S6] | 5,8 [S17] | 3,9 [S11][S12] | 12,8 [S22] |
| Écart-type de la longueur (m) | 2,5 [H] | 0,6 [H] | 0,7 [H] | 1,7 [H] |
| Largeur = hauteur | L/4,5 [S5] | L/4,5 [S5] | L/4,5 [S5] | L/4,5 [S5] |
| Vitesse de nage moyenne | 3,7 km/h [S8] | 2,41 km/h, proxy [S18] | 3,4 km/h [S13] | 5,33 km/h [S23] |
| Forme de la loi de Weibull (k) | 1,48 [S1][H] | idem | idem | idem |
| Vitesse de descente (m/s) | 1,07–1,83 [S9] | 1,3–1,7 [S19] | 1,6–2,4 [S14] | 0,9–2,0, proxy [S24] |
| Distance de réaction (m) | 10–1200 [S1][H] | idem | idem | idem |
| P(au-dessus de 5 m), moyenne | 0,30 [S7][S10][H] | ≤ 0,18 [S20] | 0,76 [S15] | 0,73 [S22] |
| P(au-dessus de 15 m), moyenne | 0,38 [S7][S10][H] | ≤ 0,18 [S20] | 0,76 [S15] | 0,91 [S22] |
| États sans réaction au navire | repos [S10] | — | — | repos de nuit [S25][H] |
| Létalité (GLM) | « Not Humpback » [S4] | hors domaine ⚠ | hors domaine ⚠ | « Not Humpback » [S4] |

---

## 2. Les sources, et ce qu'elles fournissent

### Modèle et choix des espèces

| # | Référence | Utilisée pour |
|---|---|---|
| S1 | Blondin H. et al. (2025). *Vessel strike encounter risk model…* Sci. Rep. 15:736. [PMC11699073](https://pmc.ncbi.nlm.nih.gov/articles/PMC11699073) ; code : [SEFSC/VesselStrikeRiskModel](https://github.com/SEFSC/VesselStrikeRiskModel) | Forme de la Weibull (k = 1,48) et distance de réaction (10–1200 m), reprises faute de données par espèce |
| S2 | Carrillo M. & Ritter F. (2010). *Increasing numbers of ship strikes in the Canary Islands.* J. Cetacean Res. Manage. 11(2):131–138. [PDF IWC](https://journal.iwc.int/index.php/jcrm/article/download/618/342) | **Choix des espèces** : sur 59 collisions (1991–2007), 24 cachalots (41 %), 10 cachalots pygmées, 7 baleines à bec de Cuvier, 6 globicéphales, 9 rorquals dont 2 rorquals de Bryde. 44 % des cas concernent des jeunes, d'où l'écart-type de longueur du cachalot |
| S3 | Arbelo M. et al. (2023). *Review and update of cetacean ship strikes in the Canary Islands.* ULPGC. [accedacris](https://accedacris.ulpgc.es/handle/10553/122006?locale=en) | Données plus récentes : 81 cétacés de 12 espèces touchés entre 1999 et 2022, dont 3 rorquals de Bryde ; 2,02 collisions de cachalots par an en moyenne |
| S4 | Garrison L.P. et al. (2025). *The effects of vessel speed and size on the lethality of strikes of large whales in U.S. waters.* Front. Mar. Sci. 11:1467387. [article](https://www.frontiersin.org/articles/10.3389/fmars.2024.1467387/full) | Courbe de létalité : coefficients du modèle final publié (tableau 3), contrôlés sur ses prédictions (tableau 4). Calibrée sur les grandes baleines ; le jeu de données contient 4 cachalots |

### Morphologie

| # | Référence | Utilisée pour |
|---|---|---|
| S5 | Revue sur la forme du corps des odontocètes (Evol. Biol. 2023, [doi:10.1007/s11692-023-09605-4](https://link.springer.com/article/10.1007/s11692-023-09605-4)) ; aussi [wildliferesearch.com](https://wildliferesearch.com/rehab_course/natural-history-locomotion-water/) | Rapport longueur/diamètre d'environ 4,5 (fourchette observée chez les cétacés : 3 à 8), d'où largeur = hauteur = L/4,5 |
| S6 | NOAA Fisheries, [Sperm Whale](https://www.fisheries.noaa.gov/species/sperm-whale) | Femelles jusqu'à 35 ft (10,7 m), mâles environ 52 ft (15,8 m) |
| S11 | NOAA NMFS (archive), [Short-finned pilot whale](https://webarchive.library.unt.edu/eot2008/20090509125520/http:/www.nmfs.noaa.gov/pr/species/mammals/cetaceans/pilotwhale_shortfinned.htm) | Longueur moyenne : femelles 3,7 m, mâles 5,5 m |
| S12 | NOAA Fisheries, [Short-finned pilot whale](https://www.fisheries.noaa.gov/species/short-finned-pilot-whale?page=2) | Un mâle adulte pour huit femelles, d'où la moyenne pondérée (8×3,7 + 5,5)/9 = 3,9 m |
| S17 | NOAA Fisheries, [Cuvier's beaked whale](https://www.fisheries.noaa.gov/species/cuviers-beaked-whale?page=4) | 15 à 23 ft (4,6–7,0 m), sans dimorphisme sexuel de taille |
| S22 | Constantine R. et al. (2015). *Mitigation of vessel-strike mortality of endangered Bryde's whales in the Hauraki Gulf.* Biol. Conserv. 186:149–157. [PDF](https://cetaceos.webs.ull.es/papers/2015/Constantine%20et%20al%202015-%20Ship%20strikes%20of%20Brydes%20whales.pdf) | Longueur moyenne de 12,8 m (8,6–15,4 m, 14 individus) **et** temps près de la surface (voir plus bas) |

### Vitesse de nage horizontale

| # | Référence | Utilisée pour |
|---|---|---|
| S8 | Whitehead H. (1989). *Formations of foraging sperm whales off the Galápagos.* Can. J. Zool. [notice](https://openpolar.no/Record/crcansciencepubl:10.1139%2Fz89-303/Details) | Cachalots en alimentation : environ 2 nœuds (3,7 km/h) |
| S16 | Straley J.M. et al. (2014). Endang. Species Res. 24. [PDF](https://cascadiaresearch.org/wp-content/uploads/2015/09/Straley_et_al_sat_tag_sperm_whale_ESR-v24_-2014.pdf) | Vérification : 1,3 km/h en alimentation, 5,4 km/h en transit. Utile si un état « transit » est ajouté |
| S13 | *First insights on the horizontal movements of short-finned pilot whales in the Gulf of Mexico.* Mar. Ecol. 42(3), doi:10.1111/maec.12656. [notice](https://vufind-test.katalog.k.utb.cz/SummonRecord/FETCH-LOGICAL-c3016-49428ad116b0a2d52bf194c3be8214fbf4ddf9f517ee4b7458570f3f21af27143) | Globicéphale : 3,4 km/h en moyenne |
| S18 | Baird R.W. et al. (2009/2010). *Movements of satellite-tagged Cuvier's and Blainville's beaked whales in Hawai'i.* [PDF DTIC](https://apps.dtic.mil/sti/pdfs/ADA539298.pdf) | **Proxy** : baleine à bec de Blainville, 2,41 km/h (médiane). Aucune valeur équivalente pour le Cuvier |
| S23 | Liu M. et al. (2021). *First satellite tracking of Bryde's whale in the Beibu Gulf.* JMSE 9:796. [notice](https://agris.fao.org/search/fr/records/67597c44c7a957febdf89208) | 5,33 ± 4,01 km/h, un seul individu. Un relecteur juge l'estimation probablement **surévaluée** : à tester en sensibilité |

Ces vitesses sont des déplacements nets entre localisations satellite ou des vitesses de groupe : elles **sous-estiment** la vitesse de nage instantanée. Dans le modèle de rencontre, v_w ≪ v_navire, donc l'effet sur λ est négligeable.

### Plongée : vitesse de descente et temps près de la surface

| # | Référence | Utilisée pour |
|---|---|---|
| S7 | Watwood S.L. et al. (2006). *Deep-diving foraging behaviour of sperm whales.* J. Anim. Ecol. 75:814–825. [notice](https://openpolar.no/Record/crwiley:10.1111%2Fj.1365-2656.2006.01101.x) | Cycle moyen : 45 min de plongée et 9 min en surface, d'où P = 9/54 = 0,17 en alimentation. Plus de 72 % du temps en cycles d'alimentation (budget-temps) |
| S9 | Miller P.J.O. et al. (2004). *Swimming gaits, passive drag and buoyancy of diving sperm whales.* J. Exp. Biol. 207:1953. [notice](https://openpolar.no/Record/fthighwire:oai:open-archive.highwire.org:jexbio:207%2F11%2F1953) | Descente à 1,45 ± 0,19 m/s, d'où la plage moyenne ± 2 écarts-types. Un individu au repos vers 10 m |
| S10 | Miller P.J.O. et al. (2008). *Stereotypical resting behavior of the sperm whale.* Curr. Biol. 18:R21. [notice](https://openpolar.no/Record/ftunstandrewcris:oai:research-portal.st-andrews.ac.uk:publications%2F0b519f39-c159-45d3-b195-034afbd59cd5/Details) ; [St Andrews](https://research-portal.st-andrews.ac.uk/en/publications/stereotypical-resting-behavior-of-the-sperm-whale/) | Les drift-dives (repos vertical juste sous la surface) occupent 7,1 % du temps. Un groupe n'a **pas réagi** au passage d'un navire, d'où `Unresponsive["repos"]` |
| S14 | Aguilar Soto N. et al. (2008). *Cheetahs of the deep sea: …pilot whales off Tenerife.* J. Anim. Ecol. 77:936. [PDF](https://www.whoi.edu/cms/files/Aguilar_Soto_et_al_39489.pdf) | **Données des Canaries** : descente à 2 ± 0,2 m/s, croisière vers 2 m/s, sprints jusqu'à 9 m/s. Le temps en surface n'est pas publié |
| S15 | Alves F. et al. (2014). *Daytime dive characteristics from six short-finned pilot whales off Madeira.* Arquipélago 31:1–8. [notice](https://repositorio.uac.pt/signposting/describedby/733f731f-531d-48d2-b02d-4a32880a3283) | Macaronésie, de jour : 76,3 % du temps « en surface », une plongée étant définie comme une immersion au-delà de 10 m. Le seuil réel est donc 10 m, pas 5 ni 15 m |
| S19 | Tyack P.L. et al. (2006). *Extreme diving of beaked whales.* J. Exp. Biol. 209:4238. [PDF](https://cetaceos.webs.ull.es/papers/2006/Tyack%20et%20al%2006.pdf) | Cuvier : descente à 1,5 m/s (1,3–1,7). Données de mer Ligure ; les Blainville de cette étude ont été balisés à El Hierro |
| S20 | Barlow J. et al. (2020). *Variation in dive behavior of Cuvier's beaked whales with seafloor depth, time-of-day…* MEPS. [PDF](https://mail.navymarinespeciesmonitoring.us/index.php/download_file/view/2378) | Temps au-dessus de 50 m : 12 % le jour, 25 % la nuit. Sert de **borne haute** pour 5 et 15 m |
| S21 | Shearer J.M. et al. (2019). *Diving behaviour of Cuvier's beaked whales off Cape Hatteras.* R. Soc. Open Sci. 6:181728. [PMC6408375](https://pmc.ncbi.nlm.nih.gov/articles/PMC6408375) | Recoupement : 12,5 à 15,3 % du temps au-dessus de 50 m selon les balises ; intervalles en surface de 2 à 8 min |
| S22 | Constantine et al. (2015), voir plus haut | Rorqual de Bryde : 73 % du temps au-dessus de 8,5 m et 91 % au-dessus de 14 m (tirant d'eau maximal des navires du golfe). Utilisés pour P5 et P15 |
| S24 | Kok A.C.M. et al. (2023). *Kinematics and energetics of foraging behavior in Rice's whales of the Gulf of Mexico.* Sci. Rep. [PMC10238412](https://pmc.ncbi.nlm.nih.gov/articles/PMC10238412) | **Proxy** (le rorqual de Rice était l'ancien « Bryde's du golfe du Mexique ») : descente de 0,9 et 2,0 m/s (2 individus). La nuit, 85 % du temps au-dessus de 15 m, ce qui recoupe S22 |
| S25 | Izadi S., Johnson M., Aguilar de Soto N., Constantine R. (2018). *Night-life of Bryde's whales.* Behav. Ecol. Sociobiol. 72:78. [St Andrews](https://research-portal.st-andrews.ac.uk/en/publications/night-life-of-brydes-whales-ecological-implications-of-resting-in/) | Repos **uniquement la nuit**, avec une vigilance réduite qui augmente le risque de collision. D'où l'état `repos_nuit` sans réaction |

### Contexte (pour le rapport)

| # | Référence | Intérêt |
|---|---|---|
| S26 | Fais A. et al. (2016). *Abundance and distribution of sperm whales in the Canary Islands.* PLoS ONE 11:e0150660. [PDF](https://epic.awi.de/40792/1/journal_pone_0150660.PDF) | Cachalots présents toute l'année ; carte de densité exploitable pour l'environnement |
| S27 | Díaz-Delgado J. et al. (2019). *Fat embolism and sperm whale ship strikes.* Front. Mar. Sci. 6:379. [article](https://www.frontiersin.org/articles/10.3389/fmars.2019.00379) | Près de 60 % des morts de cachalots aux Canaries sont dues à des collisions |
| S28 | Ritter F., Aguilar de Soto N., Martín V. (2019). *Towards ship strike mitigation in the Canary Islands.* IWC SC/68A/HIM/15. [PDF](https://m-e-e-r.de/wp-content/uploads/2019/06/SC_68A_HIM_15_Towards-Ship-Strike-Mitigation-in-the-Canary-Islands.pdf) | Types de ferries et vitesses (catamarans rapides vers 20–35 nœuds), utiles pour l'agent Navire |

### Trafic : ferries et bateaux d'observation (agents Navire, données `server/data/trafic/`)

| # | Référence | Utilisé pour |
|---|---|---|
| S29 | Decreto 178/2000 du Gouvernement des Canaries, régulant l'observation des cétacés. [Juriscan](https://www3.gobiernodecanarias.org/juriscan/ficha.jsp?id=35230) ; résumé officiel : [webtenerife](https://www.webtenerife.co.uk/what-to-do/nature/whale-and-dolphin-watching/normativa/) | Bateaux d'observation : **60 m** minimum des animaux, **30 min** d'observation au plus, vitesse lente (`agents.Observation`) |
| S30 | Real Decreto 1727/2007, mesures de protection des cétacés. [BOE](https://boe.es/buscar/act.php?id=BOE-A-2008-516) ; [MITECO, AROC](https://www.miteco.gob.es/en/biodiversidad/temas/biodiversidad-marina/habitats-especies-marinos/especies-marinas/aroc.html) | Zone d'exclusion de **60 m**, **4 nœuds** au plus dans l'espace de protection, zone de 300 m (`ObsKn`, `ApproachDist`, `MinDist`) |
| S31 | Offres des opérateurs du sud-ouest de Tenerife, 2026 : [Peter Pan, Los Cristianos](https://whalewatchingtenerife.org/excursions/peter-pan-whale-watching) ; [tourscanner](https://tourscanner.com/l/tenerife/i/whale-watching) ; [Barceló, Puerto Colón](https://www.barcelo.com/guia-turismo/en/spain/tenerife/experiences/620/) | Sorties de **2 à 3 h**, départs vers 11 h, 13 h 30 et 15 h 30, zone de recherche à 4–5 km au large en direction de La Gomera ; ports de Los Cristianos, Puerto Colón et Los Gigantes |
| S32 | Europa Press / Diario de Avisos (2018). *Exigen controlar la observación de cetáceos, tras denunciar unos 70 barcos ilegales.* [article](https://diariodeavisos.elespanol.com/2018/04/exigen-controlar-la-observacion-de-cetaceos-con-unos-70-barcos-ilegales/) ; GBIF.ES (2024), [présentation](https://gbif.es/wp-content/uploads/2024/11/05_01_Presentacion_Jornadas_Noviembre-2024.pdf) | **41** bateaux autorisés à Tenerife, basés dans 4 ports (dont Marina del Sur à Las Galletas) ; environ **70** bateaux sans licence selon l'association (option `-observation-illegaux`) ; activité concentrée au large d'Adeje, bien plus faible à Gran Canaria |
| S33 | Horaires des compagnies (Fred. Olsen Express, Naviera Armas, Baleària, Líneas Romero, Biosfera Express) relevés via les agrégateurs le 26/11/2026 : URL par ligne dans `server/data/trafic/horaires_ferries.csv` | Débits imposés des 9 lignes de ferry (traversées par semaine et par sens × 2 × 52) |
| S34 | Blondin H. et al. (2025), voir S1 | Facteur de correction des petits navires absents de l'AIS (≈ 3,5 pour les navires de moins de 65 pieds) : option `-petits` |

### Effectifs et habitat des cétacés (`server/internal/scenario/habitat.go`, données `server/data/cetaces/`)

| # | Référence | Utilisé pour |
|---|---|---|
| S26 | Fais et al. (2016), voir plus haut | **Cachalot** : 224 individus (IC 95 % 120–418) dans 52 933 km², entre l'isobathe 500 m et 27 km au-delà ; détections croissantes avec la profondeur ; plus fortes concentrations au nord de La Palma et entre Tenerife et Gran Canaria |
| S35 | Servidio A. et al. (2019). *Site fidelity and movement patterns of short-finned pilot whales within the Canary Islands.* Aquatic Conserv. [PDF](https://research-repository.st-andrews.ac.uk/bitstream/10023/20554/1/Servidio_etal_2019_AquatCons_SiteFidelityMovementPilotWhaleCanaryIslands.pdf) | **Globicéphale** : observations surtout entre 900 et 1200 m (moyenne 1077,5 m), à 5,76 km de la côte en moyenne ; 2,16 observations / 100 km à Tenerife contre 0,64 à La Gomera, aucune à El Hierro ; groupes de 16 individus en moyenne ; 63 % de transients |
| S36 | IMMA *Canary and Madeira Islands* (factsheet). [marinemammalhabitat.org](https://www.marinemammalhabitat.org/factsheets/canary-and-madeira-islands-imma/) | Globicéphales du SO de Tenerife : 362 résidents (2015–2020) ; 636 ou 1 247 selon l'inclusion des transients (Servidio 2014). Cuvier d'El Hierro : 39 (2012–2015) |
| S37 | Vacas Fumero L. (2021). TFG, Université de La Laguna. [riull](https://riull.ull.es/xmlui/handle/915/25099) | **Cuvier** d'El Hierro : 47 individus (ET 4,97) en 2018–2019, effectif stable depuis 2004 |
| S38 | Arranz P. et al. (2014). *A new method to study inshore whale cue distribution from land-based observations.* Mar. Mamm. Sci. 30:810. [PDF](https://cetaceos.webs.ull.es/papers/2013/Arranz_et_al-2014-%20Whale%20cue%20distribution%20from%20land-based%20observation-Marine_Mammal_Science.pdf) | **Baleines à bec** d'El Hierro : densité maximale vers l'isobathe 1000 m ; 90 % des groupes entre 325 et 1660 m |
| S39 | Ferreira R. et al. (2021). *Bryde's whales in the North-East Atlantic: site fidelity and connectivity between oceanic archipelagos.* Aquatic Conserv. 31:2938. [notice](https://openpolar.no/Record/crwiley:10.1002%2Faqc.3665) | **Rorqual de Bryde** : catalogue de 51 individus aux Canaries ; visiteur saisonnier ; échanges avec Madère |
| S40 | Herrera I. et al. (2021). *Distribution of cetaceans in the Canary Islands.* Front. Mar. Sci. 8:669790. [article](https://www.frontiersin.org/journals/marine-science/articles/10.3389/fmars.2021.669790/pdf) | Bryde : vu près des côtes, surtout à Gran Canaria, plus fréquent en été ; globicéphales surtout dans la ZEC Teno-Rasca |
| S41 | TFG Université de La Laguna, *Modelado espacial de la distribución de la familia Balaenopteridae en las Islas Canarias (Red CetAVist).* [riull](https://riull.ull.es/xmlui/handle/915/11593) | Rorquals : meilleur habitat entre Tenerife et La Gomera, puis sud de Gran Canaria ; pics de mars à mai et en septembre |
| S42 | *Assessing cetacean occurrence along a fixed transect in the Madeira archipelago* (ISPA). [notice](https://openpolar.no/Record/ftispalisboa:oai:repositorio.ispa.pt:10400.12%2F7632/Details) | Bryde : préférence pour les eaux côtières (Madère) |

### Bruit des navires et réaction des cétacés (`server/internal/env/noise.go`, `server/internal/agents/whale.go`)

| # | Référence | Utilisé pour |
|---|---|---|
| S43 | Veirs S., Veirs V., Wood J.D. (2016). *Ship noise extends to frequencies used for echolocation by endangered killer whales.* PeerJ 4:e1657. [PMC4800784](https://pmc.ncbi.nlm.nih.gov/articles/PMC4800784) | **Niveaux sources par type** (dB re 1 µPa @ 1 m, large bande) et vitesse de mesure : cargo 175, pétrolier 174, passagers 166, pêche 164, divers 163, plaisance 159 ; écart-type entre navires de 4 à 9 dB ; **perte de propagation 18,6 · log10(r)** |
| S44 | Arranz P., Aguilar de Soto N., Madsen P.T., Sprogis K.R. (2021). *Whale-watch vessel noise levels…* Mar. Policy 134:104776. [PDF](https://core.ac.uk/download/478623662.pdf) ; Arranz P., Glarou M., Sprogis K.R. (2021). *Decreased resting and nursing in short-finned pilot whales…* Sci. Rep. [PMC8585943](https://pmc.ncbi.nlm.nih.gov/articles/PMC8585943) | Bateaux d'observation de Tenerife : 140 dB (électrique) à 160 dB (grand catamaran) à 4–8 nœuds. Globicéphales : un moteur à essence à 60 m réduit le repos (−29 %) et l'allaitement (−81 %), un moteur électrique non ; plafond recommandé de 150 dB -> **seuil du globicéphale** |
| S45 | Chion C., Lagrois D., Dupras J. (2019). *A meta-analysis to understand the variability in reported source levels of noise radiated by ships.* Front. Mar. Sci. 6:714. [PDF](https://www.frontiersin.org/journals/marine-science/articles/10.3389/fmars.2019.00714/pdf) | **+15,39 dB par décade de vitesse** (et +12,03 dB par décade de largeur) |
| S46 | Allen J.K. et al. (2012). *Radiated noise from commercial ships in the Gulf of Maine: implications for whale/vessel collisions.* JASA 132:EL229 ; Blue, Gerstein & Forsythe (2002) JASA 112:2430 | **Ombre acoustique à l'avant** des navires (toutes classes) : le bruit d'hélice peut y devenir indiscernable du bruit ambiant. Atténuation modélisée : −12 dB sur ±30° [H] |
| S47 | Wensveen P.J. et al. (2019). *Northern bottlenose whales in a pristine environment respond strongly to close and distant navy sonar signals.* Proc. R. Soc. B 286:20182592. [PMC6452067](https://pmc.ncbi.nlm.nih.gov/articles/PMC6452067) | Baleines à bec : **seuils d'évitement de 117 à 126 dB** selon l'individu ; réaction mieux prédite par le niveau reçu que par la distance |
| S48 | Pirotta E. et al. (2012). *Vessel noise affects beaked whale behavior.* PLoS ONE 7:e42535. [PMC3411812](https://pmc.ncbi.nlm.nih.gov/articles/PMC3411812/) | Bruit d'un navire : effet sur les baleines à bec de Blainville jusqu'à 5,2 km (≈ 135 dB reçus) |
| S49 | Richter C. et al. (2006). *Impacts of commercial whale watching on male sperm whales at Kaikoura.* Mar. Mamm. Sci. 22:46 ; Oliveira C. et al. (2022). *Exposure to whale watching vessels affects dive ascents and resting behavior in sperm whales.* Front. Mar. Sci. 9:914397 | Cachalot : réactions aux bateaux réelles mais faibles (surface, respiration, repos) |
| S50 | Isojunno S. et al. (2016). *Sperm whales reduce foraging effort during exposure to 1–2 kHz sonar.* Ecosphere 7:e01568. [PDF](https://research-repository.st-andrews.ac.uk/bitstream/10023/8462/1/Isojunno_2016_SpermWhales_EA_FinalPubVersion.pdf) | Aucun changement d'alimentation lors d'une approche de navire sans sonar -> **seuil élevé pour le cachalot** |
| S51 | Aguilar Soto N. et al. (2006). *Does intense ship noise disrupt foraging in deep-diving Cuvier's beaked whales?* Mar. Mamm. Sci. 22:690. [PDF](https://cetaceos.webs.ull.es/papers/2006/Aguilar%20et%20al%2006%20_MMS2006.pdf) ; DeRuiter S.L. et al. (2013). Biol. Lett. 9:20130223. [PMC3730631](https://pmc.ncbi.nlm.nih.gov/articles/PMC3730631) | Cuvier : un navire bruyant raccourcit les plongées et réduit l'écholocation (efficacité d'alimentation divisée par deux environ) ; face au sonar, fuite rapide et silencieuse et longue pause d'alimentation -> `FleeSpeed`, `FleeMin` |
| S52 | McKenna M.F. et al. (2015). *Simultaneous tracking of blue whales and large ships demonstrates limited behavioral responses for avoiding collision.* Endang. Species Res. 27:219 | Rorqual bleu : plongée devant le navire dans 55 % des passages, **aucun évitement latéral** -> seuil élevé pour le rorqual de Bryde (la plongée est déjà dans P_avoid) |

### Zones réglementées (`server/internal/env/zones.go`, données `server/data/zones/`)

| # | Référence | Utilisé pour |
|---|---|---|
| S53 | OMI, résolution MEPC.134(53) (2005), *Désignation des îles Canaries comme zone maritime particulièrement vulnérable*. [PDF (texte espagnol)](https://prontus.directemar.cl/directemar/site/docs/20190212/20190212155805/mepc_134_53_.pdf) | Limite de la ZMPV (points A à N) ; **cinq zones à éviter** (Lanzarote, Tenerife, Gran Canaria, La Palma, El Hierro) par les pétroliers et les navires de plus de 500 de jauge brute qui transportent des hydrocarbures ou des marchandises dangereuses en vrac -> `zone_a_eviter`, scénario `-limite-zmpv` |
| S54 | Orden de 24 de enero de 1996, réserve marine de la Punta de La Restinga – Mar de las Calmas. [BOE-A-1996-2391](https://www.boe.es/buscar/act.php?id=BOE-A-1996-2391) | Sommets de la réserve et de la réserve intégrale (Roque de Naos – La Herradura) ; pêche, extraction et plongée interdites dans l'intégrale ; aucune règle de navigation |
| S55 | Orden ARM/2094/2010, réserve marine de La Palma. [BOE-A-2010-12323](https://www.boe.es/buscar/act.php?id=BOE-A-2010-12323) | Réserve entre 28°34,172' N et 28°28,337' N jusqu'à l'isobathe 1000 m ; réserve intégrale entre 28°32,936' N et 28°30,406' N jusqu'à 500 m ; **navigation à moins de 10 nœuds dans l'intégrale** (art. 4.2.c) ; mouillage interdit |
| S56 | Orden de 19 de mayo de 1995, réserve marine de La Graciosa et des îlots du nord de Lanzarote. [BOE-A-1995-13433](https://www.boe.es/buscar/act.php?id=BOE-A-1995-13433) ; projet d'arrêté de 2022 (MAPA, consultation publique) | Rectangle 13°34'–13°17' W, 29°12'–29°27' N ; réserve intégrale = cercle d'un mille autour du Roque del Este (29°16'37" N, 13°20'13" W) ; le projet de 2022 prévoit de réduire la vitesse (pas encore adopté) |
| S57 | Normes des capitaineries maritimes sur la navigation près des côtes, par ex. Capitanía Marítima de Melilla, résolution 1/2025 ([BOME-A-2025-727](https://bomemelilla.es/bome/descargar/BOME-A-2025-727.pdf)) et de Málaga, résolution du 3 mars 2026 ; art. 73 du règlement général des côtes (RD 876/2014) | Bande de baignade non balisée = 200 m devant les plages, 50 m ailleurs, **3 nœuds au plus** ; entrée et sortie des ports à 3 nœuds au plus pour la plaisance. Sous la résolution de 1 km : non modélisé |
| S58 | MITECO, projet d'arrêté des ZEC marines des Canaries (annexe, version de travail) ; avant-projet de loi du Parc national marin du Mar de las Calmas (consultation de 2025) | Projets non adoptés : 12 nœuds dans une bande côtière de 300 m ; futur parc national de 24 823 ha au sud d'El Hierro. Non intégrés |

**Constat sur les données EMSA (analyse, voir `server/data/trafic/controle_horaires.csv`).** Sur les lignes de ferry, la carte « autre » est aussi dense, voire plus, que la carte « passager » (Los Cristianos–San Sebastián : 1 435 contre 439 passages par an). Les ferries rapides (« high speed craft », AIS 40–49) sont classés « autre » par EMSA. Une fois les deux cartes additionnées, les horaires valent 1,2 à 2,4 fois le trafic vu par la carte, ce qui reste cohérent avec les trous de couverture AIS.

---

## 3. Hypothèses et limites à signaler

1. **États « sans réaction » (cachalot au repos, rorqual de Bryde au repos de nuit).** C'est le paramètre qui pèse le plus sur les résultats. Dans `go test -v`, il fait passer la probabilité de collision après une rencontre à environ 0,37 pour le rorqual de Bryde face à un navire de classe L à 15 nœuds. Sans lui, on serait proche de 0. Il faut le rendre **activable dans l'interface** et comparer les deux cas, comme les auteurs de S1 encadrent leurs estimations avec et sans évitement.
2. **Seuils de profondeur approchés.**
   - Globicéphale : le seuil publié est 10 m, appliqué à la fois pour 5 m et pour 15 m.
   - Baleine à bec de Cuvier : seule la valeur au-dessus de 50 m est publiée. Elle sert de borne haute, ce qui **surestime** le risque.
   - Rorqual de Bryde : 8,5 m et 14 m servent pour 5 m et 15 m.
3. **Proxys d'espèce.** Vitesse du Cuvier prise sur le Blainville (S18) ; descente du rorqual de Bryde prise sur le rorqual de Rice (S24).
4. **Données hors Canaries.** Seule S14 (globicéphales de Tenerife) vient de l'archipel. Le reste provient de Madère, des États-Unis, de Méditerranée et de Nouvelle-Zélande.
5. **Létalité.** Le GLM (S4) a été ajusté sur les grandes baleines. Pour le globicéphale (environ 4 m) et la baleine à bec de Cuvier (environ 6 m), il sort de son domaine de validité. Le moteur encadre donc leur létalité : hypothèse basse = le GLM, hypothèse haute = toute collision avec un navire de 19,8 m ou plus est mortelle [H] (`LethalityOutOfDomain`, option `-letalite-odontocetes`). Le **nombre de collisions** reste l'indicateur le plus sûr pour ces deux espèces.
6. **Budgets-temps jour/nuit fixés à 50/50** [H]. On peut les remplacer par l'heure simulée, puisque le moteur Go gère une horloge.
7. **Effectifs des cétacés hors des zones étudiées** (habitat.go). Seules des zones de référence ont une estimation : SO de Tenerife (globicéphale), El Hierro (Cuvier), eaux territoriales (cachalot). Ailleurs, les poids par île sont des hypothèses : le reste de Tenerife vaut 0,15, les îles orientales 0,05, et les Cuvier hors d'El Hierro 0,25. Les totaux qui en résultent (1665 globicéphales, 350 Cuvier) sont des ordres de grandeur, à faire varier avec `-cetaces`.
8. **Réaction au bruit.** Les seuils viennent surtout d'expériences avec des sonars (baleines à bec) ou des bateaux d'observation (globicéphales), et non de navires de commerce. Les niveaux sont large bande, sans pondération par l'audition de chaque espèce. La fuite est modélisée comme un éloignement horizontal ; les changements de plongée ne sont pas modélisés, hormis ce que contient déjà P_avoid.
9. **Cachalot pygmée.** C'est la deuxième espèce la plus touchée (S2), mais les données de plongée sont trop rares pour le paramétrer correctement. On peut l'ajouter plus tard.

**Piste d'amélioration.** Natacha Aguilar de Soto (Université de La Laguna), déjà listée dans les contacts du README, est coautrice de S14, S19 (balises d'El Hierro), S25 et S28. Ses données DTAG des Canaries permettraient de remplacer la plupart des [H] et des proxys par des valeurs locales.
