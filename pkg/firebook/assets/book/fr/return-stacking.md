# Return stacking, overlays et portable alpha : empiler les primes

Tout diversifiant pose au rentier un problème de financement. Ajouter 10 % de trend ([[managed-futures]]) ou d'or ([[or-en-retrait]]), c'est vendre 10 % d'actions ou d'obligations. On renonce donc à une part de la prime qui fait vivre le plan ([[primes-de-risque]]). C'est le dilemme classique de la table des défenses : la protection se paie en espérance. Le **return stacking**, ou empilement de rendements, propose une troisième voie. Il loge un levier modéré à l'intérieur de fonds construits pour cela. On détient alors les diversifiants en plus du cœur actions-obligations, et non à sa place.

L'idée n'est pas une mode de forum. C'est la version grand public du **portable alpha**, une technique institutionnelle vieille de quarante ans. Les travaux de Corey Hoffstein (Newfound) et de ReSolve Asset Management l'ont remise en lumière, et une génération de fonds « efficient core » et « stacked » l'incarne aujourd'hui. Cet article vous en donne la mécanique exacte et l'arithmétique complète, coût de financement compris, celui que le marketing oublie. Il déroule aussi la leçon de 2022, la mise en œuvre européenne et les règles de dose. Après lecture, vous saurez décider si votre plan mérite un étage de plus, et surtout lequel.

::: cle L'idée en une phrase
Un future sur indice ne demande en garantie qu'une fraction de son exposition. Un fonds peut donc détenir 90 % d'actions au comptant et y superposer 60 % d'obligations via futures, soit 150 % d'exposition pour 100 € investis, dont les 50 % au-delà du capital sont financés implicitement au taux court. Détenir 67 € de ce fonds équivaut à un 60/40 classique. Il vous reste alors 33 € pour loger du trend ou de l'or sans rien avoir vendu. Ici, le levier ne sert pas à amplifier un pari. Il sert à faire tenir plus de diversification dans le même portefeuille.
:::

## La mécanique, et l'arithmétique complète

Le prototype est le fonds **90/60** : 90 % d'actions en direct et 60 % d'obligations d'État via futures, soit un 60/40 à levier 1,5. Les déclinaisons « stacked » empilent autre chose que des obligations, par exemple 100 % actions plus 100 % trend, ou 100 % obligations plus 100 % trend. Trois points d'arithmétique commandent tout le reste.

::: figure stacking-expo
Trois façons d'investir 100 € : dans le fonds 90/60, les 90 % d'actions au comptant sont complétés par 60 % d'obligations entièrement portées via futures (avec 10 % de cash en collatéral), ce qui porte l'exposition au-delà du capital investi. La version empilée détient ainsi son 60/40 et ses diversifiants à la fois.
:::

**Le coût de financement d'abord.** L'exposition au-delà de 100 % est financée au taux monétaire, le prix implicite d'un future ([[levier-et-marges]] pour la mécanique). L'étage empilé ne rapporte donc pas son rendement brut, mais son rendement **moins le cash**. Empiler des obligations qui rendent 3 % quand le taux court est à 3,5 % détruit de la valeur. La même pile redevient rentable quand la courbe retrouve une pente positive. Un étage empilé capture donc une prime au-dessus du cash, jamais un rendement absolu. D'où le critère d'admission de tout étage : a-t-il une espérance positive, nette du taux court et des frais ?

**Le frein de la volatilité (volatility drag) ensuite.** Le levier amplifie la volatilité, et la volatilité coûte en rendement composé ([[rendements-arithmetiques-geometriques]]). Un 60/40 à levier 1,5 subit un drag supérieur au 60/40 simple. Tant que les deux jambes se compensent, avec une corrélation actions-obligations négative ou nulle, l'effet reste petit devant la prime ajoutée. Ce qui mène droit au troisième point.

**La corrélation enfin, leçon de 2022 et contre-exemple de 2023.** En 2022, actions et obligations ont chuté ensemble. Le 90/60 a encaissé un peu plus d'une fois et demie la perte du 60/40 (le financement du levier et les frais s'ajoutant à la baisse), de l'ordre de −26,5 % contre −17,0 %. Le levier ne crée pas de nouvelle défense : il agrandit ce qu'on lui donne. Empiler des obligations sur des actions n'aide donc que dans les régimes où les obligations défendent ([[regimes-de-marche]]). D'où le meilleur argument, en décumulation, pour empiler un actif à corrélation vraiment basse plutôt que de la duration seule. Le trend est ici le candidat naturel, sans pour autant garantir chaque exercice : en 2023, la combinaison d'une courbe des taux fortement inversée (qui faisait perdre l'étage obligataire empilé face au taux court) et d'une année négative pour le suivi de tendance (environ −4 % sur le SG Trend Index) a fait payer l'empilement des deux côtés à la fois.

::: science D'où vient l'idée : le portable alpha institutionnel
Dans les années 1980, PIMCO lance StocksPLUS. L'exposition actions passe par des futures, qui ne mobilisent que peu de capital. Le reste est investi en obligations gérées activement. Si celles-ci battent le cash (le coût du future), le fonds bat l'indice actions. Les caisses de retraite ont généralisé ce principe sous le nom de portable alpha, l'idée de transporter une source de rendement au-dessus d'un bêta.

La crise de 2008 en a révélé la limite : des piles illiquides financées à court terme et des appels de marge en pleine panique. La version moderne « return stacked » en retient la leçon. Elle n'empile que des instruments liquides (futures sur indices, obligations d'État, programmes de trend), avec un levier plafonné et un rebalancement périodique ou par bandes dans le fonds (trimestriel ou sur seuil de ±5 % pour les fonds Efficient Core comme NTSX et NTSG, loin du reset journalier des ETF ×2), sans appel de marge pour le porteur.

Les backtests publiés vont dans le sens attendu (Newfound et ReSolve, plus les études académiques sur le 60/40 levé). Sur le long terme, un 60/40 à levier 1,5 domine le 60/40 en rendement, pour un drawdown comparable à celui d'un 100 % actions. Et l'ajout d'un étage trend améliore nettement les pires trajectoires, exactement la géométrie que cherche un rentier ([[sequence-des-rendements]]).
:::

## Ce que ça change pour un plan de décumulation

Le return stacking répond à deux situations bien précises, et il faut résister à l'envie de lui en faire dire plus.

**Situation un : le budget de diversification est douloureux.** Vous êtes convaincu par le dossier du trend (0,2 à 0,4 point de SWR sur les pires millésimes), mais amputer la poche actions vous coûte en espérance centrale. Un cœur en fonds efficient core libère la place. Le plan détient alors l'équivalent de son allocation cible et son diversifiant à la fois, et l'amélioration des queues ne se paie plus guère en médiane, pourvu que le diversifiant rapporte plus que son financement. C'est l'usage le plus propre, et le mieux étayé.

**Situation deux : le capital est un peu court.** À plan constant, un levier global de 1,1 à 1,3 relève l'espérance, et donc le taux de retrait soutenable, au prix de queues plus profondes. L'usage est défendable pour un plan jeune et flexible, dangereux pour un plan tendu. Le levier agrandit aussi le risque de séquence : relisez [[levier-et-marges]] avant toute décision, car ses cinq règles s'appliquent intégralement ici.

Et une non-situation : le stacking ne transforme pas un mauvais étage en bon. Empiler une stratégie à espérance nulle après frais, comme la plupart des « alternatifs » du chapitre [[global-macro]], ajoute du risque et du frottement pour rien. L'empilement amplifie des convictions justifiées, il n'est pas une source de rendement en soi.

## La mise en œuvre européenne, sans se raconter d'histoires

L'offre UCITS est jeune et peu fournie : c'est la vraie limite du chapitre. Les fonds efficient core existent désormais en format européen, notamment en version mondiale avec NTSG (actions mondiales plus panier de futures souverains mondiaux), aux côtés des déclinaisons américaine et zone euro, mais leurs encours restent jeunes et à surveiller. Les fonds « stacked » trend ou or, déjà rares aux États-Unis, n'ont pour la plupart pas encore d'équivalent UCITS. D'où trois disciplines d'achat. La **liquidité du véhicule** : un petit ETF à faible encours peut fermer, ce qui pour un rentier signifie une vente forcée et une facture fiscale non choisie ([[etf-ucits-europeens]]). La **transparence de la pile** : exigez de savoir exactement ce qui est empilé, à quel levier et financé comment. Un document qui ne permet pas de reconstituer « X % de ceci plus Y % de cela, moins le cash » est un refus d'achat. Le **logement** : ces fonds vivent en CTO, sans éligibilité PEA et dans de rares unités de compte. Ils entrent donc en concurrence avec le trend et l'or pour le même budget d'enveloppe ([[enveloppes-francaises]]). En pratique pour un ménage français, on ne liquide jamais un PEA plein (150 k€ d'actions monde en serre fiscale) pour acheter du 90/60 en CTO : on conserve ses actions pures en PEA et l'on concentre la brique empilée sur la poche CTO afin d'obtenir l'exposition cible à l'échelle consolidée du patrimoine.

L'alternative artisanale existe : répliquer soi-même la pile avec des futures sur un compte sur marge. Son verdict est le même que pour le trend maison. C'est un métier, avec des appels de marge, du roll trimestriel et une fiscalité pénible, à réserver aux profils qui l'exercent déjà. Le fonds à levier quotidien, de type ETF ×2, n'est pas un substitut. Son rebalancement journalier produit une érosion en marché agité, le beta slippage, qui le disqualifie comme brique de long terme.

::: astuce Tester la pile avant de l'acheter
La brique se teste avant de s'acheter. Il faut pour cela un simulateur dont le catalogue contient des historiques reconstruits de fonds efficient core et de stratégies empilées actions plus trend (pofo en embarque, calibrés sur les indices de référence). Composez votre plan actuel contre sa version « cœur levé plus trend libéré », puis lisez les trois mêmes juges que d'habitude. Le central devrait s'améliorer un peu ; s'il ne bouge pas, demandez-vous pourquoi. Le stress 1966/1973 doit s'améliorer nettement. Le drawdown réel maximal dit le prix psychologique ([[lire-un-fan-chart]]).
:::

::: exemple Libérer 33 % de diversification sans vendre une action
Plan : 1 M€, 38 000 €/an, 60 % actions / 40 % obligations, 45 ans. Version empilée : 67 % en fonds 90/60 (soit 60 d'actions et 40 d'obligations en exposition), 18 % trend, 10 % or, 5 % cash. Exposition totale ≈ 133 %, dont un étage défensif de 33 % qui n'existait pas. Lecture type au simulateur, en probabilité de ruine. Le scénario central passe de 3,9 % à 3,7 % (la prime empilée, nette du cash). Le stress de séquence passe de 5,4 % à 4,6 % (le trend et l'or travaillent les régimes longs sans avoir désarmé les actions). Le pire drawdown réel passe de −34 % à −29 %. Mais l'année 2022 rejouée montre le revers. Le cœur empilé y perd environ 26,5 % là où le 60/40 nu perd 17,0 % (soit environ −17,7 % une fois ramené aux deux tiers du portefeuille, le coût du financement en plus), et c'est le tiers libéré, grâce à un trend en grande forme cette année-là (environ +5,0 points de contribution), qui ramène le plan complet à environ −12,7 %. À l'inverse, en 2023 (courbe des taux inversée et trend négatif), l'empilement a pesé des deux côtés. La clause écrite au plan : « levier global plafonné à 1,35 ; l'étage empilé est jugé net du taux court ; si le fonds cœur ferme ou change de politique, retour au 60/40 simple sous un mois ». Sans accepter cette dépendance à l'étage de diversification, ne signez pas les autres lignes.
:::

::: figure stacking-2022
Le millésime 2022 du plan de l'exemple, posé en une addition. Le 60/40 nu perd 17,0 %, le cœur empilé 26,5 % (soit −9,5 points de facture de levier). Ramené aux deux tiers du portefeuille (+8,8 points), ce cœur ressort à −17,7 %, soit le 60/40 nu alourdi du financement de son levier. Le plan entier s'en tire à −12,7 %, parce que le tiers libéré a apporté environ +5,0 points. La thèse de l'empilement se juge là, dans son année la plus hostile.
:::

## Les règles de dose

Elles tiennent en quatre lignes. Le levier global du plan (exposition totale sur capital) reste sous 1,5, et sous 1,3 pour un plan déjà tendu ou un horizon court. L'étage empilé est réservé aux instruments à dossier solide et à corrélation basse (obligations d'État quand leur prime au-dessus du cash est positive, trend, or), jamais aux paris. Le levier vit dans les fonds, jamais sur un compte sur marge personnel adossé au portefeuille de retrait. Et le tout se juge comme n'importe quelle brique, sur les pires millésimes du simulateur et non sur le backtest de la plaquette ([[pieges-des-simulateurs]]).

## L'essentiel à retenir

- Le return stacking loge un levier modéré dans des fonds construits pour cela. Il détient les diversifiants en plus du cœur actions-obligations, au lieu de les financer en vendant ce cœur. C'est le portable alpha institutionnel en format grand public.
- L'arithmétique tient en trois lignes : tout étage empilé rapporte son rendement moins le cash, le levier amplifie le frein de la volatilité (volatility drag), et il agrandit ce qu'on lui donne. En 2022, un 90/60 a perdu 1,5 fois un 60/40 quand actions et obligations ont chuté ensemble.
- Pour le rentier, l'usage propre est de libérer le budget de diversification : cœur efficient core, trend et or dégagés, queues améliorées sans sacrifier la médiane. L'usage levier-pour-rendement existe, mais il aggrave le risque de séquence.
- L'offre UCITS est jeune. Exigez liquidité, transparence complète de la pile et logement CTO assumé. Fuyez les ETF à levier quotidien comme substituts, et l'auto-réplication sur marge sauf compétence établie.
- Dose : levier global ≤ 1,3 à 1,5, étages réservés aux primes documentées, clause de démontage écrite. L'empilement amplifie les bonnes décisions comme les mauvaises, il n'en prend aucune à votre place.

---

## Pour aller plus loin

- Corey Hoffstein (Newfound Research) et ReSolve AM : les papiers fondateurs « Return Stacking: Strategies for Overcoming a Low Return Environment » (2021) et le site [returnstacked.com](https://www.returnstacked.com).
- WisdomTree : la documentation des fonds Efficient Core (le 90/60 originel et ses déclinaisons UCITS).
- PIMCO : l'histoire de StocksPLUS et la littérature portable alpha ; AQR, « Why Not 100% Equities » (Asness, 1996), l'argument académique du 60/40 levé.
- Dans ce livre : [[levier-et-marges]] (les règles non négociables, qui s'appliquent toutes ici), [[managed-futures]] (l'étage le plus souvent empilé), [[rendements-arithmetiques-geometriques]] (le volatility drag), [[portefeuilles-tous-temps]] (le cousin sans levier).
