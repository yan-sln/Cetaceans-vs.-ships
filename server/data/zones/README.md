# Zones réglementées des Canaries

| Fichier | Contenu |
|---|---|
| `zones_reglementees.geojson` | 12 polygones (lon/lat WGS84) avec les règles appliquées aux navires. Lu par `env.LoadZones` et s'ouvre dans QGIS |
| `carte_zones.png` | Carte de contrôle : zones, trait de côte et routes des pétroliers |

Sources [S53]–[S58] dans `docs/sources/SOURCES.md`.

## Contenu

| Zone | Statut | Règle dans le modèle | Texte |
|---|---|---|---|
| 5 zones à éviter : Lanzarote, Tenerife (SO, avec La Gomera), Gran Canaria (O), La Palma, El Hierro | en vigueur | **interdites aux pétroliers**, sauf escale dans un port de la zone | OMI MEPC.134(53), annexe 2 [S53] |
| Zone maritime particulièrement vulnérable (points A à N) | scénario | aucune ; `-limite-zmpv N` y plafonne **tous** les navires à N nœuds | OMI MEPC.134(53), annexe 1 [S53] |
| Réserve marine de La Restinga (El Hierro), 805 ha | en vigueur | aucune (navigation libre) | Orden 24/01/1996 [S54] |
| … réserve intégrale Roque de Naos – La Herradura, 190 ha | en vigueur | pêche interdite (types `peche`, `petit`) | idem, art. 2 et 3 |
| Réserve marine de La Palma | en vigueur | aucune (mouillage interdit, non modélisé) | Orden ARM/2094/2010 [S55] |
| … réserve intégrale | en vigueur | **10 nœuds** pour tous ; pêche interdite | idem, art. 2, 3 et 4.2.c |
| Réserve marine de La Graciosa et des îlots du nord de Lanzarote, 71 600 ha | en vigueur | aucune (navigation libre) | Orden 19/05/1995 [S56] |
| … réserve intégrale : cercle d'un mille autour du Roque del Este | en vigueur | pêche interdite | idem, art. 2 et 3 |

Format d'une règle (propriété `regles`) : `types` (absent = tous), `interdit`, `sauf_escale`, `vitesse_max_kn`, `peche_interdite`.

## Comment le moteur s'en sert

- **Vitesse** : chaque navire perçoit la limite la plus stricte de la zone où il se trouve pour son type (`Environment.SpeedLimitAt`).
- **Zones interdites** : au chargement, une route qui traverse une zone interdite à son type sans y faire escale est retirée, avec un avertissement (`env.RouteForbidden`, contrôle tous les 250 m). Avec les routes AIS actuelles, **aucune n'est retirée** : les pétroliers respectent déjà les zones à éviter, et les trois routes qui y entrent desservent Santa Cruz de La Palma ou La Estaca.
- **Pêche** : un pêcheur ou un petit bateau tire son lieu de pêche hors des réserves intégrales (jusqu'à 20 tirages).
- `-zones ""` désactive toutes les zones.

## Choix de tracé et écarts

- **Limites « jusqu'à la côte »** (zones à éviter de Tenerife et de Gran Canaria) : la limite est tracée dans les terres (méridiens 16°42' W et 15°37' W), puisque la grille exclut déjà la terre.
- **El Hierro** : au sud, la limite de la zone vulnérable (points L–M–N), coupée par les méridiens 17°42' W et 18°21' W.
- **La Palma** : la limite au large est l'isobathe 1000 m (500 m pour la réserve intégrale), tirée des isobathes EMODnet 2022. Le polygone fait ainsi 8 900 ha de mer, contre 3 455 à 3 564 ha annoncés officiellement : l'isobathe EMODnet passe plus au large que celle de la carte marine de 2001. L'effet sur les résultats est négligeable.
- Les surfaces de La Restinga (805 ha contre 746 ha d'eaux extérieures) et de La Graciosa (71 600 ha contre 70 700 ha) concordent.

## Règles espagnoles non modélisées (résolution de 1 km)

- **Zone de baignade** : 3 nœuds au plus dans la bande de 200 m devant les plages et de 50 m ailleurs, quand elle n'est pas balisée (art. 73 du règlement général des côtes, normes des capitaineries maritimes) [S57].
- **Entrée et sortie des ports** : 3 nœuds ou vitesse minimale de manœuvre pour la plaisance ; les limites des navires de commerce sont fixées port par port par les autorités portuaires [S57].
- Ces deux règles s'appliquent à quelques centaines de mètres de la côte, en dessous de la taille d'une cellule. Les cétacés du modèle n'y vont presque jamais.
- **Observation des cétacés** : 4 nœuds à moins de 300 m des animaux, 60 m au minimum. Déjà appliqué par l'agent `WhaleWatchingBoat` [S29][S30].

## Projets, non intégrés

- Projet d'arrêté des ZEC marines des Canaries : 12 nœuds dans une bande côtière de 300 m [S58].
- Projet de nouvel arrêté de la réserve de La Graciosa (2022) : réduction de la vitesse maximale, chiffre non publié [S56].
- Parc national marin du Mar de las Calmas (El Hierro, 24 823 ha) : avant-projet de loi soumis à consultation en 2025, pas encore voté [S58].

## Effet mesuré (8 jours de juin, graine 1)

| Scénario | E[morts] | Écart |
|---|---|---|
| Sans zones (`-zones ""`) | 1,306 | — |
| Règles en vigueur (défaut) | 1,306 | 0 |
| `-limite-zmpv 10` | 0,760 | −42 % |

Les règles en vigueur ne changent rien aux résultats : les pétroliers évitent déjà les zones à éviter, et les réserves sont petites et loin des routes. La limite de 10 nœuds dans toute la zone vulnérable réduit surtout les morts de globicéphales (−64 %) et de rorquals de Bryde (−36 %), ainsi que celles dues aux ferries (−72 %). Les ferries parcourent alors deux fois moins de distance, faute de temps pour faire autant de rotations : une partie de la baisse vient donc d'un trafic moindre, ce qui n'arriverait pas si les compagnies gardaient leurs horaires avec plus de navires.
