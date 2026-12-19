# Rendre un Monte-Carlo pertinent (blending, régimes, stress)

Un Monte-Carlo naïf (tirages gaussiens indépendants, paramètres copiés de l'historique récent, plan caricatural) est pire qu'inutile. Il est convaincant. Il produit de beaux cônes et des probabilités à trois décimales à partir d'hypothèses qui sous-estiment systématiquement le risque d'un rentier ([[pieges-des-simulateurs]]).

La bonne nouvelle : chacun de ses défauts a une correction connue, documentée par la recherche, et implémentable. Cette page présente les six corrections qui transforment le générateur de nombres en instrument de planification, dans l'ordre où elles s'appliquent : calibrer les entrées sans hériter du biais de sa propre fenêtre (le « blending », l'idée la plus importante et la moins connue), épaissir les queues, réintroduire la mémoire des marchés (les régimes), ancrer aux valorisations, confronter aux données brutes, et simuler le vrai plan plutôt que sa caricature.

Ces six corrections forment aussi une grille d'évaluation. Devant un simulateur, la bonne question n'est pas combien de trajectoires il tire, mais lesquelles de ces corrections il applique, et lesquelles il laisse de côté sans le dire.

::: cle Le principe directeur
Il n'existe pas de « meilleur modèle » ; il existe un modèle **central** aux hypothèses explicites (calibré, corrigé, tiré vers la prudence là où l'information manque) et des **contre-lectures** autour de lui (l'optimiste, vos données rejouées ; les plus dures, le stress, le siècle mondial et la décennie perdue). Ce ne sont pas des bornes de votre risque, mais autant de questions différentes posées au même plan. Rendre un Monte-Carlo pertinent, ce n'est pas trouver la vérité. C'est construire ce faisceau, et décider dedans. Toute la suite détaille la fabrication du faisceau.
:::

## Correction 1 : le blending, ou comment ne pas croire sa propre fenêtre

Le problème fondamental de la calibration : les paramètres de votre portefeuille (μ, σ, df) ne peuvent s'estimer que sur son historique, disons vingt ans. Or vingt ans, statistiquement, c'est presque rien pour une moyenne. L'erreur-type sur μ vaut environ σ/√n, soit ±2,5 points avec σ = 11 %. Autrement dit, l'estimation « 6,8 % réel » ne place la vraie moyenne entre 4,3 % et 9,3 % qu'à un écart-type (68 % de confiance, soit une chance sur trois d'être en dehors) ; à 95 % de confiance, la fourchette s'élargit presque de 2 % à 12 %. Et ce n'est pas qu'imprécis, c'est **biaisé** : votre fenêtre est celle qui vous a mené à la cible, donc probablement favorable ; elle ne contient qu'un ou deux régimes de marché sur les quatre possibles ([[regimes-de-marche]]).

La réponse statistique classique s'appelle le rétrécissement (shrinkage), l'intuition de James-Stein. Quand une estimation individuelle est bruitée, on améliore en général la prévision en la tirant vers une moyenne de référence plus large. Le résultat est démontré sous des hypothèses précises ; son usage ici est une règle prudente qui s'en inspire, pas un théorème. Ici, cela revient à mélanger les paramètres ajustés sur vos fonds avec un **prior** issu d'un échantillon immensément plus profond, l'expérience mondiale de long terme (μ ≈ 4,5 % arithmétique réel, σ ≈ 13 %, df ≈ 4, les valeurs prudentes que suggère le siècle développé, [[anarkulova-cederburg]]).

Reste à choisir le poids du mélange. Une règle simple suffit à le doser honnêtement : **le poids du prior croît avec ce que l'horizon dépasse l'historique disponible**, plafonné à 50/50. Cette règle reste une heuristique pragmatique de dosage, pas un seuil de suffisance statistique (vingt ans de données conservent une large erreur-type et un seul régime macro). Elle évite simplement de laisser une fenêtre courte gouverner seule un horizon deux fois plus long : pour un plan de 45 ans face à 20 ans d'historique, le mélange atteint son plafond de 50/50, moitié vos fonds et moitié le siècle. Votre portefeuille atteint alors le modèle central par ses statistiques, jamais par sa séquence particulière. Ses vertus mesurables (diversification, volatilité contenue) sont créditées, mais pas sa chance de fenêtre.

Trois remarques d'usage. D'abord, le blending s'applique à μ, σ et df : la prudence porte aussi sur les queues. Ensuite, un prior unique calibré pour un portefeuille équilibré à dominante actions comporte une limite symétrique : sur un portefeuille très défensif (par exemple 30/70, dont le μ historique serait de 2,5 % et σ de 6 %), le mélange vers (4,5 %, 13 %) **remonte** à la fois l'espérance de rendement et la volatilité ; vérifiez donc toujours les paramètres effectifs après mélange. Enfin, le blending s'applique aussi à ce que vous saisissez à la main : dans pofo, un μ construit par briques (building-blocks, [[rendements-attendus]]) est lui aussi mélangé tant que l'historique chargé est plus court que l'horizon ; pour simuler vos briques telles quelles, utilisez le mode sans portefeuille.

## Corrections 2 et 3 : les queues, puis la mémoire

**Les queues** : remplacer la gaussienne par une Student-t dont le df est ajusté sur le kurtosis mensuel de vos fonds ([[queues-epaisses]]). La correction est locale, à un seul paramètre, et son effet est direct. Les années catastrophiques retrouvent leur vraie fréquence dans le modèle central, pas seulement dans un scénario de stress annexe. C'est un choix de conception important : beaucoup d'outils gardent un central gaussien « pour la lisibilité » et relèguent les queues dans un mode expert que personne n'ouvre.

**La mémoire** : le central corrigé reste i.i.d. Ses mauvaises années tombent au hasard, jamais en grappes, alors que les vraies traversées difficiles sont des épisodes (2000-2002, 2007-2009, 1973-1974, et leurs versions longues). D'où le stress de séquence, une chaîne de Markov à deux états, normal et « baissier », construite avec trois propriétés précises. Un, les marchés baissiers persistent : y entrer est rare, y rester probable. On obtient ainsi des épisodes d'environ trois ans et ~19 % d'années de marché baissier au total, cohérent avec l'histoire. Deux, la volatilité est amplifiée dans le marché baissier (× 1,5) : les crises sont agitées, pas seulement baissières, et c'est là que loge l'asymétrie négative (skew) observée dans les faits ([[queues-epaisses]]). Trois, et c'est le point méthodologique décisif : le modèle est à **moyenne préservée**, sa moyenne de long terme étant exactement celle du central. Le stress ne cache donc aucun pessimisme sur le niveau moyen. Il n'isole pas pour autant l'**ordre** pur, car sa volatilité accrue en marché baissier élargit aussi la distribution. L'écart de ruine entre le central et le stress montre ce que coûtent des mauvaises années regroupées et un peu plus fortes, c'est-à-dire le risque de séquence tel qu'on le vit ([[sequence-des-rendements]]).

La variante extrême complète l'arsenal, la décennie perdue : un régime de marché baissier long et profond à la manière du Japon des années 1990, délibérément non compensé (la moyenne est dégradée, d'autant plus que la volatilité du modèle est forte). Ce n'est plus une estimation, c'est un crash-test. La question qu'on lui pose n'est pas « quelle est ma ruine ? » mais « peut-on y survivre ? », et la réponse attendue n'est pas un pourcentage confortable mais un plan de traversée ([[marche-baissier-en-retraite]]).

## Correction 4 : les ancres, ou l'information du présent

Le blending corrige le passé, c'est-à-dire votre fenêtre. Il reste aveugle au présent : où en sont les valorisations aujourd'hui ? Un même portefeuille n'a pas la même espérance à CAPE 20 et à CAPE 38 ([[valorisations-et-cape]]), et aucune moyenne historique, si bien mélangée soit-elle, ne porte cette information. D'où l'idée d'ancrer le modèle, c'est-à-dire de réécrire ses paramètres avec une information extérieure à votre portefeuille. Deux ancres méritent le détour.

**L'ancre CAPE** remplace la seule moyenne du central par l'estimation qu'implique le CAPE du jour (~1/CAPE), en laissant σ et df à leurs valeurs ajustées. Dans pofo, cette ancre s'applique à tout le portefeuille, après le blending : σ et df gardent leur rapprochement vers le prior quand l'historique est court. Elle comporte une limite assumée : c'est le CAPE des actions américaines (S&P 500) qui pilote alors la moyenne de l'ensemble, sans pondérer à part les obligations ni les actions hors États-Unis, souvent moins chères. C'est la correction prospective : le modèle central cesse de supposer que la décennie décisive ressemblera à la moyenne des décennies, et suppose qu'elle ressemblera à ce que les prix actuels permettent. En marché cher, elle est la plus dure des corrections. C'est normal, c'est elle qui porte la mauvaise nouvelle. Peu d'outils grand public la proposent. TPAW Planner est l'exception la plus notable, avec des espérances d'actions dérivées du CAPE du jour, en 1/CAPE brut ou en régression sur ce même 1/CAPE.

**Le prior broad-sample** (à ne pas confondre avec la colonne broad-sample, qui rejoue des données) réécrit les trois paramètres d'un coup avec ces valeurs prudentes, l'équivalent d'un blending poussé à 100 %. Utile comme contre-lecture prudente, ou comme position par défaut pour qui se méfie de tout ajustement sur données récentes.

Reste le garde-fou déjà posé ailleurs, mais qui prend ici toute sa portée : ces mécanismes **ne s'empilent pas** ([[rendements-attendus]]). Blending automatique, μ manuel, ancre CAPE et prior broad-sample sont quatre façons de calibrer le même modèle central. On en choisit une, les autres servent de contre-lectures. La prudence est un budget, pas une vertu cumulable.

## Corrections 5 et 6 : les données brutes, et le vrai plan

**Correction 5 : garder les données en juges.** Toutes les corrections précédentes raffinent un modèle paramétrique, et le risque ultime serait de ne plus regarder que lui. D'où la règle : garder en permanence sous les yeux les modèles de données (fenêtres historiques, bootstrap de vos fonds, broad-sample du siècle), qui ne dépendent d'aucun paramètre saisi ([[historique-vs-parametrique]]). Ils jouent le rôle de la réalité dans la pièce. Si le central corrigé s'écarte beaucoup des fenêtres historiques, l'écart rend visible le biais de votre fenêtre. S'il s'écarte du broad-sample, l'écart peut venir du portefeuille (le vôtre contre le 60/40 domestique que simule le broad-sample) comme des hypothèses de calibration, et ne permet pas à lui seul d'en identifier la cause. Le désaccord entre modèles n'est pas un défaut à résoudre, c'est le produit fini ([[ruine-et-probabilites]]). Si votre outil ne sait afficher qu'un modèle à la fois, reconstituez ce contradictoire à la main, en rejouant le même plan dans un rejeu historique (cFIREsim, FICalc) et dans un bootstrap (Portfolio Visualizer).

**Correction 6 : simuler le plan réel.** La dernière correction ne porte pas sur le marché, mais sur vous. Un moteur parfait appliqué à un plan caricatural (retrait rigide éternel, sans pension, sans impôts, sans buffer) produit des chiffres sans objet. Le réalisme du plan compte autant que celui du marché : la pension à sa date ([[retraite-legale]]), les revenus d'appoint des premières années, la fiscalité qui majore chaque vente, le buffer avec ses règles de consommation et de recharge ([[recharger-ou-pas]]), et surtout votre règle de dépense (flex, guardrails avec plancher, VPW, ABW, [[panorama-strategies-retrait]]). Chacun de ces éléments déplace la ruine de plusieurs points, soit davantage que bien des débats de modélisation. C'est la force distinctive de la simulation ([[monte-carlo-forces-faiblesses]]) : cette complexité-là est gratuite, et ne pas s'en servir est un gâchis.

::: science Ce que dit la littérature de chaque correction
Chaque correction a sa généalogie académique : le shrinkage des estimations de rendement remonte à James-Stein (1961) et à son application en finance par Jorion (1986, « Bayes-Stein estimation ») ; les queues Student-t à Praetz (1972) et Blattberg-Gonedes (1974) ; les régimes de Markov à Hamilton (1989), devenus l'outil standard des marchés baissiers persistants ; l'ancrage aux valorisations à Campbell-Shiller (1988) et sa version taux-de-retrait à Kitces (2008) et ERN (volet 54) ; le bootstrap par blocs à Politis-Romano (1994), appliqué au problème du rentier par Anarkulova-Cederburg (2023). Rien dans cette liste n'est exotique. C'est la boîte à outils normale de l'économétrie financière, simplement appliquée avec constance à un problème que les outils grand public traitent avec les moyens de 1998.
:::

## Le tout assemblé : une montée en pertinence, chiffrée

Suivons un même plan à travers les corrections, pour voir ce que chacune coûte ou révèle. Plan : 1,4 M€, 50 000 €/an, 45 ans, portefeuille mondial avec 18 ans d'historique favorable (μ ajusté brut, 6,5 % réel, σ 11 %, kurtosis mensuel 8).

| Étape | Nature / Modèle | Ruine | Apport |
|---|---|---|---|
| 0 | Modèle naïf : gaussien i.i.d., μ historique brut (6,5 %, σ 11 %), plan rigide sans pension | ~1 % | Le chiffre de brochure |
| 1 | Modèle central : + blending vers le prior broad-sample (μ 5,5 %, σ 12 % au plafond 50/50, toujours gaussien) | ~4 % | La fenêtre favorable cesse de faire loi |
| 2 | Modèle central : + Student-t (df ajusté ≈ 5,2 mélangé au prior df 4 → df ≈ 4,6) | ~5,5 % | Les catastrophes retrouvent leur fréquence |
| 3 | Modèle central ancré : ancre CAPE à la place du μ mélangé (en marché cher, μ ramené vers ~3 %, σ et df mélangés conservés) | ~9 % | Le présent entre dans le modèle |
| 4 | Contre-lecture de séquence : stress (moyenne préservée, marchés baissiers persistants ou « sticky bears ») | ~12 % | Le coût des mauvaises années regroupées (+3 points) |
| 5 | Crash-test externe : broad-sample (60/40 domestique du siècle, hors de vos poids) | ~13 % | Épreuve de régimes extrêmes, à ne pas confondre avec les modèles de votre portefeuille |
| 6 | + le vrai plan : pension 14 k€ en année 16, flexibilité écrite −10 % | central ~3,5 %, stress ~6 % | Le réalisme du plan rend ce que la rigueur du modèle avait retiré |

Les étapes 0 à 4 raffinent le modèle paramétrique de votre portefeuille ; l'étape 5 change de nature et passe à un crash-test externe sur un 60/40 domestique ; l'étape 6 réintroduit le réalisme du plan. La trajectoire 1 % → 9 % → 3,5 % raconte toute la philosophie : le naïf flattait (1 %), la rigueur dégrise (9-13 %), et le réalisme d'un plan complet redonne des marges honnêtes (3,5-6 %). Le chiffre final ressemble au chiffre naïf, mais il n'a plus rien à voir. Il a été gagné contre les pièges, pas obtenu par eux, et l'on sait exactement quelles hypothèses le portent et quelles marges le défendent.

## L'essentiel à retenir

- Un Monte-Carlo devient pertinent par six corrections ordonnées : blending des paramètres vers le prior broad-sample (l'antidote au biais de sa propre fenêtre, dosé par le déficit d'historique face à l'horizon), queues Student-t ajustées, régimes à moyenne préservée pour la mémoire (le stress montre le coût des mauvaises années regroupées), ancres au présent (CAPE), données brutes gardées en juges, et simulation du plan réel.
- Le produit fini n'est pas un chiffre mais un faisceau : un central honnête encadré de bornes ; on décide dans le faisceau, sur les modèles durs.
- Les calibrations ne s'empilent pas : blending ou μ manuel ou ancre CAPE comme central, les autres en contre-lectures ; la prudence cumulée en triple couche se paie en années de travail.
- Le réalisme du plan (pension, revenus, fiscalité, règles de dépense) pèse souvent plus que les raffinements de marché. C'est la complexité gratuite de la simulation, servez-vous-en.
- Chaque correction a trente ans de littérature derrière elle. La difficulté n'est pas d'en trouver une bonne, c'est de les appliquer **toutes**, par défaut, sans en réserver la moitié à qui saura les demander.

---

## Pour aller plus loin

- Jorion, « Bayes-Stein Estimation for Portfolio Analysis » (1986) : le shrinkage appliqué aux rendements.
- Hamilton, « A New Approach to the Economic Analysis of Nonstationary Time Series » (1989) : les régimes de Markov.
- Early Retirement Now, volet 54 (les règles CAPE) et volet 15 (la mesure du risque de séquence) ([[serie-ern]]).
- Dans ce livre : [[la-machine-pofo]] et [[utiliser-la-page-fire]], pour ces six corrections telles que pofo les implémente.
- La suite : [[regimes-de-marche]] (le fondement économique des sticky bears et des quatre saisons macro).
