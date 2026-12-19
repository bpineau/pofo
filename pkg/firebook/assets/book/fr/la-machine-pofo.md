# Sous le capot : comment pofo calcule ce livre

Ce livre cite le simulateur FIRE de pofo à chaque chapitre. Le dernier article lui rend la politesse : voici, sans boîte noire, ce que la machine calcule exactement. Nous verrons d'où viennent ses données (les historiques reconstruits, le panel du siècle, le CAPE vivant). Puis comment le modèle central se fabrique, du portefeuille de vos lignes aux paramètres ajustés puis mélangés. Ce que chaque colonne du tableau tire des données, dans le récapitulatif technique des six lentilles. Comment le noyau de simulation déroule un plan année par année : règles de dépense, fiscalité qui majore les ventes, buffer et ses seuils, flux. Et ce que chaque section du simulateur calcule. Dans l'esprit de tout le livre, nous assumerons enfin les **limites** de l'ensemble. Un outil dont on ne connaît pas les simplifications est un oracle, et ce livre en a assez dit contre les oracles ([[pieges-des-simulateurs]], [[monte-carlo-forces-faiblesses]]). Ce chapitre est aussi le plus « versionné » du livre, car la machine évolue. Le volet « How this machine works » de la page elle-même fait foi pour l'état exact du moment ([[utiliser-la-page-fire]]).

::: cle La philosophie de conception, en trois choix
**Un** : tout en **réel**. Les séries sont déflatées par l'IPCH et les retraits fixés en pouvoir d'achat constant. L'inflation moyenne entre ainsi dans la machine par construction, et le risque d'un épisode inflationniste dans les colonnes de régimes ([[inflation-et-taux-de-retrait]]). **Deux** : le **faisceau** plutôt que le verdict. Les trois familles de modèles du livre ([[historique-vs-parametrique]]) s'organisent dans l'interface en deux grands groupes (modèles empiriques tirés des données et modèles paramétriques), déployés en **six colonnes** dans le bandeau (dont deux que vos curseurs ne peuvent pas influencer) et en **quatre lentilles** côte à côte en §01 ; les données restent juges. **Trois** : le **plan réel** plutôt que la caricature. On simule vos règles de dépense, la fiscalité de vos ventes, votre buffer. La complexité du plan est gratuite en simulation, on ne s'en prive donc pas ([[rendre-monte-carlo-pertinent]]).
:::

## Les données : ce que la machine sait du monde

**Les historiques longs de vos fonds.** En mode portefeuille, pofo étend chaque ligne au-delà de son historique coté. Les extensions SIM raccordent des backcasts documentés : indices longs, composites reconstruits. Chaque recette est calibrée et versionnée. Les managed futures, par exemple, sont un backcast TSMOM à volatilité contrôlée ([[managed-futures]]). Puis tout est converti en euros et **déflaté** par l'IPCH (`^HICP-FR`). Le panel final est une matrice de rendements **réels mensuels** de vos lignes, sur plusieurs décennies.

**Le siècle des seize pays.** Le modèle broad-sample embarque le panel académique Jorda-Schularick-Taylor (rendements réels annuels actions/obligations de 16 pays développés, 1870-2020) : la matière du rejeu « destins nationaux » ([[anarkulova-cederburg]]).

**Le CAPE embarqué.** La série de Shiller (1881 à aujourd'hui) est embarquée dans le binaire à la compilation (mise à jour lors des rafraîchissements de données de référence), avec un indicateur de péremption (`Stale`) dès que la dernière observation a plus de 366 jours. Le §00 du simulateur et l'ancre CAPE s'en nourrissent ([[valorisations-et-cape]]).

## Le pipeline du modèle central

De vos lignes au modèle Student-t central, le chemin passe par cinq étapes ([[rendre-monte-carlo-pertinent]] justifie chacune d'elles).

1. **Le panel mensuel réel**, aux poids **courants** de vos curseurs de lignes.
2. **L'ajustement.** On calcule μ (la moyenne **arithmétique annuelle** réelle réalisée), σ (la dispersion mensuelle mise à l'échelle annuelle) et df (`min(4 + 6 / excès de kurtosis, 30)`, estimé sur les rendements mensuels, soit les queues de **vos** fonds, [[queues-epaisses]]). Ainsi calculé, le σ se place plus bas que la volatilité quotidienne annualisée des brochures.
3. **Le blending (en mode portefeuille uniquement).** Lorsque le simulateur s'appuie sur un portefeuille (`Panel != nil`), les paramètres ajustés (ou retouchés à la main) sont rapprochés du prior broad-sample (μ 4,5 %, σ 13 %, df 4, un portefeuille d'actions mondiales), à proportion de la part de l'horizon que l'historique ne couvre pas, sans dépasser 50/50 : avec 20 ans d'historique pour un horizon de 40, un σ saisi à 7 % est simulé à 10 %. En mode paramétrique pur (sans portefeuille), aucun mélange n'est appliqué et vos trois curseurs bruts sont simulés tels quels. Votre portefeuille atteint le central par ses statistiques, jamais par sa séquence.
4. **Les ancres et options de modèle.** L'ancre CAPE s'applique **après** le mélange : elle remplace uniquement la moyenne μ mélangée par le rendement arithmétique qu'impliquent les valorisations (`1/CAPE + σ²/2`, calculé avec le σ déjà mélangé), tout en laissant σ et df à leurs valeurs mélangées. Le bouton « Broad-sample prior », lui, impose ce prior d'un coup en réécrivant les trois curseurs (rien à voir avec la colonne Broad sample). L'option de **glidepath montant** (*rising-equity glidepath*, 30 % actions glissant vers 75 %) remodèle quant à elle la trajectoire d'allocation du modèle central pour protéger les premières années. Aucune de ces options ne touche aux colonnes historiques, broad-sample comprise.
5. **Le tirage.** Des années Student-t indépendantes sont tirées puis composées, et le frein de la volatilité (volatility drag) émerge par construction ([[rendements-arithmetiques-geometriques]]).

::: figure pipeline-pofo
Architecture complète du moteur : les deux colonnes empiriques contournent les curseurs, la chaîne paramétrique applique le blending avant l'ancre CAPE (qui remplace uniquement μ), et le crash-test broad-sample tourne sur son propre panel JST 60/40 hors portefeuille.
:::

**Les six colonnes du bandeau, en un tableau** ([[historique-vs-parametrique]] pour la grille de lecture) :

| Colonne | Groupe | Moyenne μ | Volatilité σ et queues df | Séquence des années |
|---|---|---|---|---|
| **Historical windows** | Empirique | Rendements réels mensuels du portefeuille aux poids courants (curseurs ignorés) | Rendements réels du portefeuille | `NPaths` fenêtres historiques tirées avec remise sur le panel (refus si historique < horizon) |
| **Block bootstrap** | Empirique | Rendements réels mensuels du portefeuille aux poids courants (curseurs ignorés) | Rendements réels du portefeuille | Bootstrap stationnaire (blocs aléatoires, 24 mois en moyenne) |
| **Student-t** | Paramétrique | Curseur μ (ajusté + mélangé en mode portefeuille ; l'ancre CAPE remplace μ après mélange) | Curseurs σ et df (ajustés + mélangés en mode portefeuille) | Indépendante (i.i.d.) : chaque année tirée séparément |
| **Sequence stress** | Paramétrique | Même moyenne de long terme que Student-t par construction | Même σ et df, mais volatilité ×1,5 en régime baissier | Chaîne de Markov à deux états (sticky bears : ~19 % d'années baissières par épisodes de ~3 ans) |
| **Broad sample** | Empirique externe | Panel JST : 16 pays développés (1870-2020) en 60/40 domestique (portefeuille et curseurs ignorés) | Empirique du panel JST | Blocs de 10 ans en moyenne tirés chacun dans un seul pays (guerres incluses, coupures aux années manquantes) |
| **Lost decade** | Paramétrique stress | μ central abaissé par le creux (non préservée : μ − 0,8 σ en régime baissier) | σ et df centraux, volatilité ×1,4 en régime baissier | Régime baissier collant à la japonaise (un tiers du temps par épisodes de 10 ans) |

Deux précisions utiles sur ces colonnes. Dans **Sequence stress**, la volatilité d'ensemble monte légèrement à cause du facteur ×1,5 en phase baissière, si bien que l'écart avec le central mesure surtout le prix de l'ordre des rendements, pas lui seul ([[sequence-des-rendements]]). Dans **Lost decade**, la profondeur du creux croît avec la volatilité saisie : pour μ 4,5 %, le régime baissier rend −0,3 % réel à σ 6 % (le minimum du curseur web), −1,9 % à σ 8 %, et −5,9 % à σ 13 %. C'est un test d'endurance construit, pas la probabilité d'une décennie japonaise pour votre portefeuille.

## Le noyau : un plan déroulé année par année

Chaque trajectoire simulée est une comptabilité complète, sous les conventions simplifiées décrites ici ([[monte-carlo-forces-faiblesses]]). Le noyau déroule, dans l'ordre, quatre gestes à chaque pas de temps. Le pas par défaut est **annuel** dans le bandeau et dans les sections §01-§06 et §09 (pour la vitesse et la comparabilité). L'option **retraits mensuels** (`monthly withdrawals`) affine uniquement les sections **§07 et §08**, et ne s'applique pas aux règles fonction de la richesse (`Percent`, `ABW`, `Bounded`, qui composent les douze mois puis tournent en annuel) ni aux modèles annuels (`Broad sample`, `Sequence stress`, `Lost decade`, `Glidepath`). Le retrait se fait en début de période : 100 de capital, 10 de besoin et +10 % de rendement laissent 99 en fin d'année, pas 100.

1. **Le besoin** de la période est fixé selon la règle active, puis diminué des **flux** entrants du moment : la pension à partir de son année, le side income jusqu'à la sienne, ainsi que les éventuels **flux datés ou ponctuels** (*dated flows* / *lumps*). Attention au sort de la **rente viagère** : dans l'interface web, la rente (conjointe, indexée sur l'inflation, taux réel 1 % sur la table réglementaire TGF05) n'est achetée et versée **qu'en §05 (mortalité)** ; elle reste volontairement ignorée dans le bandeau et dans toutes les autres sections à horizon fixe, où une rente viagère payée sur un horizon fixe créerait un gain artificiel. Chaque règle a sa formule : fixe indexé sert le besoin réel inchangé ; flex applique la coupe si le drawdown dépasse le seuil ; Guyton-Klinger joue les ±10 % aux bornes ±20 % du taux initial, avec plancher ; les **guardrails par risque** (Kitces/Morningstar) appliquent les mêmes ±10 % autour du taux sûr pour l'horizon restant (lu sur la richesse totale, pensions actualisées incluses), avec plancher et plafond de hausse ; le pourcentage fixe prend une part du portefeuille courant ; **ABW** re-cote chaque année l'annuité sur la **valeur liquidative nette d'impôt** (portefeuille net de fiscalité latente + buffer + pensions actualisées) au taux géométrique mesuré du modèle ; bounded suit le corridor Vanguard (+5 % / −2,5 %). Le cliquet ne s'applique qu'au retrait fixe ou flexible, et le sourire (comme la dérive des dépenses) module les règles à besoin, pas les règles sur richesse ([[panorama-strategies-retrait]]).
2. **La source** du retrait est choisie. Le buffer paie d'abord si le drawdown dépasse son seuil (10 % par défaut), les poches sinon. Le buffer se recharge ensuite progressivement, sans dépasser son plafond, quand le calme revient, et cesse d'être rechargé à l'année choisie ([[recharger-ou-pas]], la mécanique décrite là-bas est littéralement celle du code).
3. **La fiscalité** est appliquée. Chaque vente est **majorée** pour livrer le net : le taux porte sur la part de gain. Cette part se règle au départ (50 % par défaut, car aucune longue accumulation n'a un prix de revient égal à sa valeur), puis suit le chemin, montant avec les hausses et l'inflation qui érode le prix de revient réel, comme le PMP français ([[flat-tax-et-imposition]]). Les enveloppes optionnelles se vident dans un ordre fixe, **CTO puis PEA puis assurance-vie** (un ordre simple, pas une optimisation fiscale) : le PEA applique 18,6 % de prélèvements sociaux sur les gains, et l'assurance-vie applique 17,2 % de PS plus 7,5 % d'IR au-delà d'un abattement annuel de **9 200 €** (couple) codé par défaut.
4. **Le rendement** de la période est appliqué à ce qui reste dans les poches.

La ruine est constatée la première année où le retrait prévu ne peut plus être financé en entier, avec sa date. Tout le reste est enregistré : richesse, dépenses servies, temps sous l'eau. La machine tire 2 000 trajectoires par défaut, et le curseur monte à 10 000.

## Les sections : qui calcule quoi

Voici le tour rapide, chaque section renvoyant à sa lecture ([[utiliser-la-page-fire]]).

- **§00** : le CAPE du jour sur son siècle.
- **§01** : les cônes des quatre lentilles (percentiles par date, huit chemins à rangs réguliers dont les rouges comptent la ruine, axe écrêté à 10×, et un **grand livre cliquable année par année** sur chaque trajectoire d'exemple, [[lire-un-fan-chart]]).
- **§02** : votre plan rejoué aux dates célèbres (1929, 1966, 2000, Japon 1990) sur des séries longues **100 % actions locales réelles** (un étalon de croissance pur, et non un 60/40 ni un portefeuille couvert en euros).
- **§03** : la ruine conditionnée au rendement de la première décennie de chaque trajectoire (la séquence rendue visible).
- **§04** : la distribution du niveau de vie **servi** et son financement (le juge des règles flexibles).
- **§05** : la mortalité d'un couple français croisée à la ruine (« alive, broke or gone »), seule section où la **rente viagère** est activée, plus la distribution des legs et les **causes** d'échec (krach précoce, érosion ou longévité, le diagnostic qui choisit la parade).
- **§06** : la frontière des règles (ruine × variabilité du vécu) et les sensibilités des leviers.
- **§07** : l'arbitrage du buffer (balayage 0-10 ans) et l'histogramme du **temps de récupération par épisode** (*Recovery time*, durée pour regagner le sommet précédent à chaque passage sous l'eau).
- **§08-09** : le détail chiffré au modèle sélectionné (dont les années cumulées médianes sous l'eau ; dans le tableau des modèles, la ruine suit votre règle, mais le taux sûr est résolu en retrait fixe), puis le **solveur**, les mouvements équivalents qui ramènent la ruine sous votre seuil (le menu anti-OMY, [[une-annee-de-plus]]).

::: attention Les limites assumées, en face
Voici la liste que le volet « caveats » de la page affiche, commentée point par point.

- Le **portefeuille est agrégé** avant simulation. Il n'y a pas de rotation fine entre classes pendant les trajectoires ; la grille des régimes sert à la conception, et la machine teste ensuite la composition retenue ([[regimes-de-marche]]).
- Le **central est i.i.d.** Les colonnes stress et broad-sample existent précisément pour cette limite.
- La **fiscalité** reste simplifiée : une part de gain commune, un taux par enveloppe à calibrer soi-même, un ordre de retrait fixe ([[flat-tax-et-imposition]]).
- Les **historiques** de vos fonds sont une fenêtre favorable. Le blending et les avertissements le disent, mais aucun correctif ne rend une fenêtre courte exhaustive.
- La **mortalité** est ignorée par défaut, et le §05 la réintroduit.
- Le **hors-champ** habituel demeure : divorce, dépendance, queues politiques, renvoyés aux marges et aux chapitres dédiés ([[hyperinflation-et-extremes]]).

De tout le livre découle une règle de lecture : lire chaque colonne pour la question qu'elle pose (votre portefeuille, ou un étalon externe), pousser l'horizon au-delà de l'espérance de vie, et traiter les décimales en ordinal ([[ruine-et-probabilites]]).
:::

## Vérifier par soi-même

La machine s'audite de trois façons. D'abord, le moteur est du code Go inspectable : dans le dépôt pofo, les modèles, les règles et les recettes de backcast sont lisibles et testés, et les goldens comparent les calculs à des références externes gelées. Ensuite, les **grands résultats** du livre s'y reproduisent en quelques minutes. Le SAFEMAX à ~4 % sur 30 ans sort des fenêtres historiques ; la falaise de Trinity apparaît en balayant le taux ; l'effet des régimes collants se lit en comparant le central et le stress ; l'effet pension se voit en basculant son curseur. Les chapitres correspondants donnent chaque recette. Enfin, les **désaccords** avec d'autres outils s'expliquent par la grille d'audit : queues, mémoire, frictions, échantillon ([[pieges-des-simulateurs]]). Le simulateur coche les cases que la plupart de ses équivalents grand public laissent vides, et affiche celles qu'il laisse vides lui-même. C'est le critère final proposé au lecteur pour **tout** outil, celui-ci compris. La question n'est pas « a-t-il raison ? », car personne n'a raison sur 45 ans, mais « sait-on ce qu'il fait, et le dit-il ? ».

## L'essentiel à retenir

- Trois choix de conception : tout en réel (IPCH), le faisceau de modèles (deux colonnes insensibles aux curseurs, les données restent juges), le plan réel simulé (règles, fiscalité, buffer, flux, année par année).
- Le central se fabrique en cinq étapes : panel mensuel réel de **vos** lignes → ajustement (μ arithmétique annuel, σ mensuel annualisé, df via le kurtosis) → blending vers le prior broad-sample en mode portefeuille uniquement (plafonné 50/50) → ancres optionnelles appliquées **après** mélange (ancre CAPE remplaçant le seul μ au σ mélangé, bouton « Broad-sample prior », glidepath montant) → tirages Student-t annuels.
- Les six colonnes (deux groupes empirique/paramétrique, quatre lentilles en §01) : fenêtres historiques tirées avec remise, bootstrap par blocs, central Student-t, stress à moyenne préservée, siècle JST en 60/40 domestique (étalon externe), décennie perdue (test d'endurance). Chaque désaccord entre elles est un diagnostic ([[historique-vs-parametrique]]).
- Le noyau majore chaque vente de sa fiscalité (part de gain réglable, ordre CTO → PEA → AV), puise dans le buffer à ses seuils, encaisse pensions, side income et flux datés/ponctuels (la rente viagère n'étant active qu'en §05, et le pas mensuel qu'en §07-§08) : la mécanique de ce livre est littéralement celle du code.
- Les limites sont affichées (agrégation, i.i.d. central, fiscalité simplifiée, fenêtres courtes, hors-champ). Et c'est le critère proposé pour tout outil : non pas avoir raison, mais dire ce qu'on fait.

---

## Pour aller plus loin

- Le volet « How this machine works » et le volet « Method & honest caveats » du simulateur FIRE de pofo : l'état exact et à jour de la machine.
- Le mode d'emploi : [[utiliser-la-page-fire]]. Les fondements de chaque choix : [[rendre-monte-carlo-pertinent]], [[historique-vs-parametrique]], [[queues-epaisses]].
- Jorda-Schularick-Taylor (le panel du broad-sample) et le site de Shiller (le CAPE) : les données publiques que la machine embarque ([[bibliotheque]]).
