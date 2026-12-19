# Moyenne arithmétique, moyenne géométrique et volatility drag

Voici la question piège la plus rentable de toute la finance personnelle : un placement fait +50 % la première année, −50 % la seconde. Rendement moyen : 0 %. Combien avez-vous gagné ?

Réponse : vous avez **perdu** 25 % (100 → 150 → 75). La « moyenne » qu'on vous a annoncée est parfaitement exacte, et parfaitement trompeuse. Cette page démonte le mécanisme. Elle explique la différence entre moyenne arithmétique et moyenne géométrique, et le frein de volatilité (volatility drag) qui les sépare. Ce drag est la clé de voûte silencieuse de tout le sujet FIRE. C'est lui qui explique pourquoi les rendements des brochures ne sont pas des rendements vivables, pourquoi la volatilité est un coût même sans krach, pourquoi les fonds à levier déçoivent, et pourquoi le taux de retrait sûr est si loin des « 7 % des actions ».

Après cette page, plus personne ne pourra vous vendre une moyenne.

::: cle Les deux moyennes
La moyenne **arithmétique** additionne les rendements et divise : (+50 − 50) / 2 = 0 %. Elle répond à « combien rapporte une année typique, prise isolément ? ». La moyenne **géométrique** compose : √(1,50 × 0,50) − 1 = −13,4 % par an. Elle répond à « à quel taux régulier mon capital a-t-il réellement crû ? ». C'est le CAGR, le seul chiffre qui décrit ce que vit un capital qui reste investi. La géométrique est toujours inférieure ou égale à l'arithmétique, et l'écart grandit avec la volatilité. Votre patrimoine vit en géométrique ; les brochures parlent en arithmétique.
:::

::: figure vol-drag
Deux placements de **même moyenne arithmétique** (7 %/an) : l'un régulier (+7 % chaque année), l'autre volatil (+27 % / −13 % en alternance, soit une volatilité σ de 20 points). Après 30 ans, le régulier vaut ×7,6, le volatil ×4,5, pour la même moyenne annoncée. L'écart est le volatility drag. La volatilité seule, sans le moindre krach, ampute la croissance composée d'environ σ²/2, ici 2 points par an.
:::

## Le volatility drag : la volatilité est un coût

L'écart entre les deux moyennes obéit à une approximation célèbre et remarquablement précise :

> rendement géométrique ≈ rendement arithmétique − σ² / 2

La lettre grecque σ (sigma) est la notation universelle de la **volatilité**, c'est-à-dire l'écart-type des rendements annuels. Elle s'écrit en fraction, et c'est là qu'on se trompe le plus souvent : 15 % de volatilité, c'est σ = 0,15, donc σ²/2 = 0,011, soit 1,1 point de rendement annuel envolé. Pas 15² / 2.

Le terme σ²/2 est précisément le **volatility drag**. Il vient d'une asymétrie que tout le monde connaît sans en tirer les conséquences. Après −20 %, il faut +25 % pour revenir. Après −50 %, il faut +100 %. Les pertes pèsent mécaniquement plus lourd que les gains de même taille, et plus les oscillations sont amples, plus la composition en souffre.

Le calcul se refait sur n'importe quelle ligne de votre portefeuille, puisque les deux ingrédients sont affichés côte à côte dans un outil de visualisation de portefeuille comme pofo. Sur les dix dernières années, le MSCI World y montre un CAGR de 13,0 % et une volatilité de 15,4 % (en dollars, nominal). Le drag vaut donc 0,154² / 2 ≈ 1,2 point : la moyenne arithmétique de ces dix années tournait autour de 14,2 %, alors que le capital, lui, n'a composé qu'à 13,0 %. L'écart de 1,2 point n'est allé nulle part. Il n'a simplement jamais existé ailleurs que dans la moyenne.

Quelques ordres de grandeur pour calibrer l'intuition (drag = σ²/2) :

| Actif | Volatilité | Volatility drag | Géométrique obtenue |
|---|---|---|---|
| Fonds monétaire | ~1 % | ~0,005 % | 7,0 % |
| Portefeuille 60/40 | ~10 % | ~0,5 % | 6,5 % |
| Actions mondiales | ~15 % | ~1,1 % | 5,9 % |
| Empilement 90/60 (type NTSG) | ~15 % | ~1,1 % | 5,9 % |
| Actions émergentes | ~22 % | ~2,4 % | 4,6 % |
| Actions à levier ×2 | ~30 % | ~4,5 % | ~2,5 % (avant frais de levier !) |

La dernière colonne part chaque fois de 7 % arithmétique, pour isoler le seul effet de la volatilité. Cette hypothèse commune est purement pédagogique : un fonds monétaire ne rapporte évidemment pas 7 %, et un levier ×2 multiplie aussi l'excès de rendement au-dessus du taux sans risque (au prix du coût d'emprunt), pas seulement la volatilité. La seule colonne qui s'applique telle quelle à chaque actif dans la vraie vie est donc la colonne centrale, le drag σ²/2 perdu chaque année.

Comparez les deux lignes à levier avec cette précaution en tête. L'empilement 90/60 porte 150 % d'exposition, et sa volatilité reste pourtant proche de celle des actions nues : le levier est étalé sur deux moteurs peu corrélés et roulé sur des contrats à terme longs, jamais remis à zéro chaque soir ([[return-stacking]]). Le ×2 quotidien, lui, empile son levier sur un seul actif et le réinitialise chaque jour : il double l'arithmétique mais quadruple la variance.

::: figure drag-volatilite
Le tableau, redressé en courbe. Le coût de la volatilité (σ²/2) croît comme son carré, si bien que le tableau, lu ligne à ligne, laisse croire à une pente douce là où la réalité s'incurve. Doubler la volatilité quadruple ce qu'elle coûte en croissance composée : de ~0 % pour le monétaire à 1,1 point par an pour les actions mondiales ou l'empilement 90/60, jusqu'à 4,5 points par an pour un ×2 quotidien à 30 % de volatilité (indépendamment de l'espérance arithmétique propre de chaque actif).
:::

D'où un phénomène qui surprend tous les débutants : un ETF à levier quotidien ×2 sur un indice volatil peut faire **moins** bien que l'indice sur longue période, alors qu'il double fidèlement chaque journée. Dès que le surcroît de drag et le coût d'emprunt dépassent le rendement supplémentaire, le levier détruit ([[levier-et-marges]]).

**Ce surcroît a un nom, le beta slippage** (le glissement du bêta, c'est-à-dire ce que la remise à niveau quotidienne du levier ajoute au frein de l'actif nu). Ce n'est pas un second phénomène. C'est le même, amplifié par le reset. Un produit à levier L remis à niveau chaque jour compose à peu près L × μ − (L − 1) × r_f − L² × σ²/2 (où r_f est le taux sans risque payé pour financer le levier, hors frais du produit), quand L fois la croissance composée de l'indice au même financement vaudrait L × μ − (L − 1) × r_f − L × σ²/2. L'écart entre les deux, (L² − L) × σ²/2, est le beta slippage. Pour L = 2 il vaut σ², soit deux fois le frein que subit l'indice lui-même, et le frein total du produit vaut alors 2σ², quatre fois celui de l'indice. À 20 % de volatilité, l'indice perd 2 points par an à la composition et le ×2 quotidien en perd 8, avant même le coût de financement de l'emprunt.

Le reset joue pourtant dans les deux sens, et c'est la partie qu'on oublie de dire. En 2013, le S&P 500 a gagné 32 % et un ×2 quotidien 73 %, soit bien plus que le double de l'indice : dans une tendance suivie, la remise à niveau réinvestit les gains chaque soir et le produit dépasse son propre multiple. En 2011, le même indice a gagné 2 % et le même produit a perdu 1 %, parce qu'un marché qui oscille sans avancer fait tourner la même mécanique à l'envers. Le beta slippage est donc une espérance, pas une taxe prélevée chaque année. Ce qui ne varie jamais, c'est le sens de l'écart face au carré du facteur de croissance de l'indice, (1 + R)² − 1 (soit deux fois son rendement logarithmique) : en 2013, 1,32² − 1 valait +74,2 %, au-dessus des +73 % du ×2 quotidien, et cet écart-là correspond à la variance réalisée (plus le coût de financement et les frais), toujours.

**Et une belle courbe ne dit rien du régime.** Devant un ×2 quotidien à l'historique lisse, la question naturelle est de savoir ce que la courbe cache. Rétrospectivement, rien : le slippage des années écoulées y est déjà retranché, jour après jour. Ce que la courbe ne porte pas, c'est le régime de volatilité qui l'a produite. Le frein croît comme (L × σ)² / 2, donc au carré de la volatilité, et le même produit ×2 perd 4,5 points par an sur un indice à 15 % de volatilité contre près de 10 points si le régime passe à 22 %. Espérance et ratio de Sharpe se dégradent bien plus vite que ceux de l'actif nu quand la volatilité monte. Or la plupart des historiques affichés sont nés dans une décennie porteuse et peu volatile, et ne contiennent tout simplement pas 2000-2009 ([[levier-et-marges]]).

La même mécanique éclaire pourquoi la diversification est le seul repas gratuit (free lunch) de la finance. Combiner des actifs décorrélés baisse σ sans baisser la moyenne arithmétique, donc augmente la géométrique. La diversification ne promet pas de meilleures années moyennes. Elle promet un meilleur effet des intérêts composés. Le mécanisme complet, prime de rééquilibrage (rebalancing premium) comprise, est dans [[pourquoi-la-diversification-marche]] ; l'assemblage dans [[portefeuilles-tous-temps]] et [[actifs-defensifs]].

::: exemple Vérifiez sur deux lignes
Actif A : +7 % chaque année, sans varier. Actif B : alternance +27 % / −13 %. Sa moyenne arithmétique est (27 − 13) / 2 = 7 %, exactement celle de A, et chacune de ses années s'écarte de 20 points de cette moyenne : σ = 20 points.

Sur 30 ans, le capital fait :

- **A** : 1,07 puissance 30 = **×7,61**.
- **B** : ses années vont par paires, une hausse puis une baisse, soit 1,27 × 0,87 = 1,1049 tous les deux ans. Trente ans font quinze paires, d'où 1,1049 puissance 15 = **×4,47**.

A finit 70 % plus riche que B, pour la même moyenne annoncée. Le 7 % n'apparaît pas dans le calcul de B parce qu'il n'y est jamais entré : c'est une moyenne d'années, pas un taux de croissance.

Vérification par la formule : le drag vaut σ²/2 = 0,20² / 2 = 0,02, soit 2 points. La géométrique prévue pour B est donc 7 − 2 = 5 %, et 1,05 puissance 30 = ×4,32, tout près du ×4,47 exact. L'approximation σ²/2 est un excellent outil de coin de table.
:::

## La cascade : de la brochure au taux de retrait

Le volatility drag est la première marche d'une cascade qui mène du chiffre marketing au chiffre vivable. Suivons « les actions font 10 % » jusqu'au taux de retrait, étape par étape :

1. **10 % arithmétique nominal** : la moyenne des années, celle des brochures et des manuels.
2. **− drag (~1,1 % à 15 % de vol)** → ~8,9 % géométrique nominal : ce que compose un capital investi. C'est cette moyenne-là que les outils de visualisation de portefeuille affichent sous le nom CAGR, jamais l'arithmétique.
3. **− inflation (~2,5 %)** → **~6,4 % géométrique réel** : la seule monnaie qui compte sur 40 ans ([[inflation-et-taux-de-retrait]]). Historiquement, les actions mondiales ont rapporté ~5 % géométrique réel ; les portefeuilles diversifiés 60/40, plutôt 3,5 à 4,5 %.
4. **− frais et fiscalité** (0,3 à 1,5 % selon vos enveloppes et véhicules, [[etf-ucits-europeens]], [[flat-tax-et-imposition]]).
5. **− prime de séquence** : même le géométrique réel net n'est retirable que si les rendements arrivent sans désordre ; leur irrégularité face à des retraits fixes coûte encore 1 à 1,5 point ([[sequence-des-rendements]]).

Arrivée : 3 à 3,5 % de taux de retrait rigide soutenable pour un horizon long, la fourchette même que la recherche moderne trouve par des chemins indépendants ([[la-regle-des-4-pourcents]], [[serie-ern]]). C'est le bord prudent de la cascade, non son milieu, car retenir le bord favorable de chaque marche laisserait plutôt 5 %. Un 60/40 parti de son propre 3,5 à 4,5 % réel y atterrit d'ailleurs par le même chemin. Ce n'est pas une coïncidence : la cascade donne l'intuition de la règle des 4 %. Sa dernière marche change pourtant de nature, car un retrait se finance sur un horizon, en consommant au besoin le capital ; son vrai calcul est celui de la décumulation ([[les-maths-du-4-pourcent]]). Mémorisez la hiérarchie : **arithmétique > géométrique > géométrique réel > taux de retrait soutenable**, avec 0,5 à 1,5 point perdu à chaque marche.

::: attention Le test du vendeur
Quand on vous annonce un rendement, posez systématiquement les trois questions de la cascade : arithmétique ou géométrique (composé) ? Nominal ou réel (net d'inflation) ? Brut ou net de frais ? « 8 % » peut signifier 6,9 % composé, 4,4 % réel, 3,4 % net : moins de la moitié du chiffre annoncé, sans aucun mensonge formel. Les rétro-projections de produits structurés et les moyennes de fonds affichent presque toujours le coin le plus flatteur du tableau. Un professionnel qui ne sait pas répondre à ces trois questions n'a pas compris son propre produit.
:::

## Trois applications directes au FIRE

**1. Calibrer un simulateur.** Les paramètres d'un simulateur sérieux travaillent en réel. Le μ demandé est un rendement réel espéré, et le moteur applique la volatilité σ pour générer les trajectoires. Le drag émerge alors tout seul dans les résultats ([[la-machine-pofo]]). Le piège classique consiste à entrer un μ arithmétique nominal (« 8 % ») : vous venez de fabriquer un monde de rêve. Repère : pour un portefeuille diversifié mondial, un μ réel de 4 à 5 % avec un σ de 12 à 15 % est la zone raisonnable. Le simulateur le pré-remplit depuis l'historique de vos fonds puis le tire vers le prior broad-sample (un prior est l'hypothèse retenue avant de regarder ses propres données, ici celle que suggère le siècle des marchés développés), précisément pour vous éviter cette erreur ([[rendre-monte-carlo-pertinent]], [[rendements-attendus]]).

**2. Juger un portefeuille de retrait.** Deux portefeuilles de même espérance arithmétique ne se valent pas : le moins volatil compose mieux et résiste mieux à la séquence, double avantage. C'est pourquoi les portefeuilles de retrait sérieux sacrifient de la moyenne pour de la régularité (obligations, or, diversification de régimes, [[allocation-actions-obligations]], [[portefeuilles-tous-temps]]) et pourquoi le « 100 % actions, c'est optimal à long terme » de l'accumulation ne survit pas au premier retrait ([[erreurs-classiques-fire]]).

**3. Lire ses propres performances.** Le « +9 % par an sur 5 ans » affiché par votre relevé peut être une moyenne arithmétique, ou la performance annualisée du fonds (CAGR ou TWRR, pondérée par le temps), qui juge le fonds indépendamment du calendrier de vos apports. Le chiffre qui mesure votre expérience d'épargnant avec vos versements et retraits est le TRI (ou MWRR, rendement pondéré par l'argent), qu'un bon outil calcule sur vos flux réels. Beaucoup d'investisseurs découvrent que leur performance composée réelle est 2 à 3 points sous leur impression. La différence part en drag, en frais et dans le calendrier des apports et des retraits : l'écart entre la performance des fonds et celle de leurs porteurs vaut 1,2 point par an dans l'étude Mind the Gap de Morningstar, sur les dix années arrêtées fin 2024.

## Pour les curieux : pourquoi σ²/2 exactement

Sans formalisme : le logarithme d'un rendement, ln(1+r), est ce qui s'additionne vraiment d'une année à l'autre (composer, c'est additionner des logs). Or ln(1+r) est une fonction concave. Elle pénalise les écarts vers le bas plus qu'elle ne récompense les écarts vers le haut. En développant ln(1+r) autour du rendement moyen μ et en prenant l'espérance, le terme de courbure en −(r − μ)²/2 fait apparaître −σ²/2 en moyenne (au premier ordre), qui mesure l'écart entre taux géométrique et arithmétique. C'est l'inégalité de Jensen rendue comptable. Le drag n'est donc ni un frottement de marché ni un coût caché. C'est une propriété mathématique de la composition, aussi inévitable que les intérêts composés eux-mêmes, dont il est exactement le côté obscur. Les modèles travaillent nativement en composition, période par période. Le drag y est donc capté par construction, pas par approximation ([[la-machine-pofo]]).

## L'essentiel à retenir

- Deux moyennes : l'arithmétique (l'année typique) et la géométrique (la croissance vécue) ; votre capital vit en géométrique, le marketing parle en arithmétique.
- L'écart est le volatility drag ≈ σ²/2 : la volatilité est un coût de composition, même sans krach, même quand la moyenne annoncée est nulle.
- La cascade brochure → vivable : − drag, − inflation, − frais, − prime de séquence ; il reste 3-3,5 % de retrait rigide soutenable, la règle des 4 % démystifiée.
- Diversifier augmente la géométrique à arithmétique égale. C'est la justification mathématique du portefeuille de retrait diversifié ; le levier fait l'inverse, et la remise à niveau quotidienne y ajoute le beta slippage, (L² − L) × σ²/2.
- Trois questions réflexes devant tout chiffre : composé ? réel ? net ? Et pour vos simulateurs : μ **réel** et modeste, jamais la moyenne de la brochure.

---

## Pour aller plus loin

- Early Retirement Now, SWR Series volet 8 (l'appendice technique) et volet 33 (calculer un taux de retrait sans simulation) : la cascade formalisée ([[serie-ern]]).
- William Bernstein, *The Intelligent Asset Allocator*, chapitre 1 : la meilleure introduction écrite aux deux moyennes.
- Markowitz (1952) et la lecture moderne « geometric mean maximization » (Kelly, Latané) : pourquoi maximiser la géométrique, pas l'arithmétique.
- La suite logique dans ce livre : [[sequence-des-rendements]] (la marche suivante de la cascade) et [[rendements-attendus]] (quelles valeurs de μ sont défendables aujourd'hui).
