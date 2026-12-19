# Décider sous incertitude : utilité, Kelly, regret et décisions robustes

Ce livre passe beaucoup de temps à répondre à des questions du type « quelle stratégie maximise le taux de retrait » ou « quelle allocation minimise la ruine ». Cet article prend un cran de recul et pose la question d'avant : **qu'est-ce qu'une bonne décision quand l'avenir est incertain ?** Car le rentier a un problème que les moyennes ignorent : il ne vit qu'une seule trajectoire. Le simulateur en tire dix mille, la vie en tire une, sans nouvelle partie. Maximiser une espérance calculée sur dix mille mondes n'est pas automatiquement le bon objectif pour quelqu'un qui n'en habitera qu'un.

La théorie de la décision réunit un siècle de travaux, entre économie, mathématiques et psychologie. Elle répond précisément à cette question. Vous verrez d'abord pourquoi l'espérance de gain est un mauvais critère, ce que corrige la notion d'utilité. Puis comment comparer deux plans risqués en un seul chiffre honnête, l'équivalent certain. Ensuite pourquoi le critère de Kelly, si séduisant, ne s'applique pas tel quel à une retraite. Enfin ce que valent le regret et la robustesse comme critères de choix, et comment tout cela se condense en un protocole de cinq règles. C'est l'article le plus conceptuel du livre, et peut-être le plus rentable. Les erreurs de critère coûtent plus cher que les erreurs de calcul.

::: cle L'idée en une phrase
Entre deux plans, ne choisissez pas celui qui a la meilleure moyenne. Choisissez celui dont vous préférez la distribution complète, pondérée par ce que chaque niveau de richesse vaut réellement pour vous. Un euro de plus quand tout va bien ne vaut presque rien ; un euro de plus dans une trajectoire ruinée vaut tout. Toute la théorie de la décision tient dans cette asymétrie, et presque toutes les recommandations prudentes de ce livre en découlent mécaniquement.
:::

## L'utilité : pourquoi la moyenne est un mauvais juge

Le point de départ classique est un paradoxe posé en 1713, celui de Saint-Pétersbourg. C'est un jeu de pile ou face à espérance de gain infinie, auquel pourtant personne n'accepterait de jouer pour plus de quelques dizaines d'euros. La résolution de Daniel Bernoulli fonde toute la suite. Ce qui compte n'est pas l'argent mais l'**utilité** de l'argent, et celle-ci croît de moins en moins vite. Passer de 500 000 € à 1 M€ change une vie ; passer de 10 M€ à 10,5 M€ ne change rien. Une fois admise cette utilité marginale décroissante (une régularité empirique sur les préférences), cette **concavité** a une conséquence directe : à espérance égale, moins de dispersion vaut plus d'utilité. L'aversion au risque n'est pas une émotion, mais la conséquence mathématique de cette concavité (l'inégalité de Jensen).

Pour le rentier, la concavité est extrême et asymétrique. La zone basse de sa distribution détruit le mode de vie, la dignité, les options. Ce sont les trajectoires qui frôlent ou touchent la ruine ([[ruine-et-probabilites]]). La zone haute, celle où l'on meurt sur un tas d'or, n'ajoute presque rien, sinon un héritage plus gros ([[depenses-en-retraite]]). Un critère qui pèse ces deux zones symétriquement, comme la moyenne, est donc structurellement inadapté au rentier. D'où une habitude constante dans ce livre. On juge les plans sur le percentile 5 et la médiane, jamais sur la moyenne ([[lire-un-fan-chart]]).

L'outil qui rend tout cela opérationnel s'appelle l'**équivalent certain**. C'est le montant garanti que vous accepteriez en échange d'une distribution risquée. Prenez deux plans de même moyenne : l'un donne 42 500 €/an à coup sûr, l'autre 20 000 ou 65 000 à parts égales selon les marchés. Pour une utilité logarithmique (aversion relative au risque γ = 1, déjà peu prudente, comme on le verra avec Kelly), cette loterie « vaut » environ 36 000 € certains ; pour une aversion au risque humaine réaliste (γ = 2 à 3, [[theorie-du-cycle-de-vie]]), son équivalent certain tombe plutôt vers **27 000 à 31 000 €**. L'équivalent certain convertit ainsi n'importe quelle loterie en un chiffre comparable (la littérature sur les règles de retrait l'applique directement sous le nom de *certainty-equivalent withdrawal* ou CEW, [[panorama-strategies-retrait]]), et il baisse d'autant plus vite que les pires scénarios du plan sont mauvais. Nul besoin de le calculer formellement pour l'utiliser. Se demander « quel revenu garanti vaudrait ce plan risqué ? » est déjà le bon geste mental, et cela dégonfle aussitôt les plans à belle moyenne dont les mauvaises années sont désastreuses.

::: figure utilite-ce
Sur une courbe d'utilité logarithmique (γ = 1), la loterie 50/50 entre 20 et 65 k€ vaut moins que son espérance de 42,5 k€ : son équivalent certain tombe vers 36 k€ (et descend vers 27 à 31 k€ pour une aversion au risque plus typique, γ = 2 à 3). L'écart entre l'espérance et l'équivalent certain est le prix du risque.
:::

## Tolérance et capacité : deux curseurs, pas un

Le vocabulaire courant confond deux choses que la décision doit séparer. La **tolérance** au risque est psychologique. C'est la baisse que vous supportez sans paniquer ni vendre ([[psychologie-du-retrait]]). La **capacité** de risque est objective. C'est la baisse que votre plan encaisse sans casser, quelle que soit votre sérénité. Un ancien trader flegmatique, avec un plan tendu à 4,5 % de retrait, a une tolérance haute et une capacité basse ; un anxieux assis sur 50 fois ses dépenses a l'inverse. La règle de composition est simple et sans exception. C'est le minimum des deux qui commande. La capacité se calcule, un simulateur fait exactement cela. La tolérance se découvre, hélas, surtout dans les vraies baisses. D'où la valeur des tests d'admissibilité par stratégie ([[choisir-sa-strategie]]) et des questions posées à froid, du type « votre retrait peut-il baisser de 20 % une année ? ».

::: science Kelly : le critère génial qu'il ne faut pas suivre
Le critère de Kelly (1956) répond élégamment à une vraie question. Quelle fraction de son capital risquer sur un pari favorable pour maximiser la croissance géométrique à long terme ([[rendements-arithmetiques-geometriques]]) ? Appliqué aux marchés, il recommande typiquement des expositions actions de 120 à 200 %.

Il souffre de trois défauts rédhibitoires pour une retraite. D'abord, il suppose un horizon infini, alors que le rentier a un horizon de 30 à 50 ans et un besoin de consommation daté. Ensuite, il est indifférent aux baisses maximales (drawdowns). Or le Kelly complet traverse sereinement des chutes de 50 % (probabilité 1/2 d'y passer un jour) et de 90 % (1/10), que le retrait transforme en ruine par risque de séquence ([[sequence-des-rendements]]). Enfin, il exige de connaître les vrais paramètres. Une petite erreur d'estimation en sur-Kelly détruit la croissance au lieu de la maximiser, car l'erreur est asymétrique.

La leçon utile est le **Kelly fractionnaire**, qui rejoint directement la part de Merton de l'article précédent ([[theorie-du-cycle-de-vie]]). En temps continu, la fraction de Kelly complète vaut (μ − r) / σ², c'est-à-dire exactement la part de Merton pour une utilité logarithmique (γ = 1). Diviser Kelly par votre aversion relative au risque γ redonne donc la formule de Merton : **w∗ = Kelly / γ**. Miser entre le tiers et la moitié de Kelly, comme le font les praticiens sérieux et comme y aboutit naturellement un portefeuille de retrait équilibré, revient donc exactement à choisir une aversion au risque γ entre 2 et 3. Si un produit ou un blog vous vend du Kelly complet pour votre retraite, il a lu la formule et pas les hypothèses.
:::

## Le regret, la satisfaction suffisante et la robustesse

L'utilité ne capture pas tout ce qui compte. Trois idées complètent la boîte à outils, toutes trois plus respectables que leur réputation.

**Le regret d'abord.** Harry Markowitz lui-même, inventeur de l'optimisation de portefeuille, racontait avoir placé sa propre épargne en 50/50 « pour minimiser mon regret futur », plutôt que selon l'optimum de sa théorie. Le critère du minimax regret consiste à choisir l'option dont le pire regret rétrospectif est le plus petit. Il est parfaitement rationnel quand on ne vit qu'une trajectoire. Il explique pourquoi garder une part d'actions dans un plan prudent, par regret de rater trente ans de hausse, et une part d'obligations dans un plan agressif, par regret du krach de l'an 1. Ces choix dominent les solutions en coin. Beaucoup d'options « tièdes » de ce livre en relèvent : la dose d'or, le corridor de retrait, le 60/40 élargi. Ce sont des minimisations de regret assumées, et c'est un compliment.

**La satisfaction suffisante ensuite** (le satisficing de Herbert Simon). L'idée est de chercher une solution suffisante plutôt que la meilleure. Un plan qui atteint 90 % de réussite, avec un revenu qui vous suffit, n'a rien à gagner à optimiser davantage. Il a même beaucoup à y perdre, en complexité, en frais et en fragilité. La question de Simon (« assez bon pour quoi ? ») sert mieux le rentier que celle de l'optimiseur (« maximal selon quel modèle ? »). Cette dernière a toujours pour vraie réponse « selon un modèle faux » ([[monte-carlo-forces-faiblesses]]).

**La robustesse enfin.** Frank Knight (1921) distinguait le **risque** (les probabilités sont connues, comme à la roulette) de l'**incertitude** véritable (les paramètres et le modèle eux-mêmes sont inconnus, comme sur les marchés financiers). Une décision robuste tient dans l'incertitude : elle reste bonne même quand le modèle qui l'a produite se trompe. Les optima de portefeuille sont notoirement des crêtes fragiles. Changer le rendement attendu d'un point déplace l'allocation « optimale » de vingt. Mais la nature nous fait une grâce, car autour de l'optimum la surface est plate. Entre 50 et 80 % d'actions, le SWR bouge à peine ([[allocation-actions-obligations]]) ; entre 5 et 15 % d'or ou de trend, idem. La bonne pratique découle de ce relief. On identifie le plateau, on s'installe en son milieu, pas au bord, où une erreur de modèle fait tout basculer, et on fuit toute recommandation qui n'existe que sur une crête. C'est l'optimisation robuste, dans sa version praticable sans mathématiques. On optimise contre la pire des hypothèses plausibles, pas pour la meilleure des estimations.

## Le protocole : cinq règles pour décider

Tout ce qui précède se condense en un protocole applicable à chaque décision du plan, de l'allocation au choix de la date ([[une-annee-de-plus]]).

1. **Jugez les décisions sur le processus**, jamais sur le résultat d'une trajectoire : une bonne décision peut mal tourner, un pari stupide peut payer, et confondre les deux sur une seule vie est l'erreur la plus chère.
2. **Comparez les plans sur le couple percentile 5 + médiane** (votre équivalent certain artisanal), jamais sur la moyenne ni sur le meilleur cas, et regardez ce que deviennent vos dépenses dans les mauvais scénarios (de combien elles passent sous l'essentiel, et pendant combien de temps).
3. **Préférez le milieu des plateaux aux sommets des crêtes**, et méfiez-vous de toute option dont la supériorité disparaît quand on bouge une hypothèse d'un point.
4. **À choix proche, minimisez le regret anticipé**, dans les deux directions (le krach précoce comme la hausse ratée).
5. **Écrivez la décision et ses conditions de révision à froid** ([[construire-son-plan]]), car la meilleure théorie de la décision du monde ne survit pas à une décision prise en mars 2020 à 23 heures.

::: exemple Deux plans, deux critères, deux gagnants
Capital 1,2 M€, besoin 40 000 €/an (3,33 %), horizon 30 ans, simulés sous un modèle Student-t (df = 5) aux hypothèses prospectives du livre ([[rendements-attendus]]) : 3,7 % réel géométrique espéré (σ = 14,5 %) pour le plan très actions, 3,3 % réel géométrique (σ = 10 %) pour le plan diversifié. Plan A : 85 % actions, retrait fixe → moyenne superbe à 30 ans (~2,2 M€), médiane à ~1,33 M€, mais ruine d'environ 14 % et percentile 5 épuisé dès l'année 22. Plan B : 65 % actions diversifiées, garde-fous flexibles (±20 % / ±10 %) avec plancher à 34 000 €/an → moyenne plus modeste (~1,3 M€) et médiane à ~1,14 M€, mais ruine divisée par quatre (~3,4 %) et percentile 5 encore positif autour de 90 000 € au bout des 30 ans, avec un retrait descendu à 34 000 € au pire moment. Au critère « moyenne », A gagne haut la main. À l'équivalent certain d'une personne prudente, B l'emporte nettement, car les ~190 000 € de médiane supplémentaire de A pèsent moins que la division par quatre du risque de ruine. À une condition, qu'il faut vérifier : que les 34 000 € du pire moment restent au-dessus du budget essentiel du ménage. Un simulateur départage d'autant mieux qu'on lui demande le bon critère. La question n'était pas « quel plan rapporte le plus ? » mais « quelle distribution préférez-vous habiter ? ».
:::

## L'essentiel à retenir

- Vous ne vivez qu'une trajectoire. L'espérance calculée sur dix mille mondes n'est donc pas votre critère ; l'utilité l'est, concave et brutalement asymétrique autour de la ruine. Elle justifie de juger tout plan sur le percentile 5 et la médiane.
- L'équivalent certain (« quel revenu garanti vaudrait ce plan risqué ? ») est le convertisseur universel entre plans ; il dégonfle mécaniquement les belles moyennes à queue laide.
- La décision obéit au minimum de deux curseurs : la tolérance (psychologique, découverte dans les baisses) et la capacité (objective, calculée par un simulateur).
- Kelly maximise la croissance géométrique sous des hypothèses (horizon infini, zéro consommation, paramètres connus) qui sont toutes fausses en retraite ; retenir l'idée du Kelly fractionnaire, fuir le Kelly complet.
- Regret minimisé, satisficing et robustesse (le milieu du plateau, pas le bord) sont de vrais critères de choix, pas des renoncements ; le protocole tient en cinq règles, et la cinquième (décider à froid, par écrit) porte toutes les autres.

---

## Pour aller plus loin

- Nicolas Bernoulli (1713), l'énoncé du paradoxe de Saint-Pétersbourg, et Daniel Bernoulli (1738), sa résolution par l'utilité ; Von Neumann & Morgenstern pour la théorie de l'utilité espérée.
- Herbert Simon, « A Behavioral Model of Rational Choice » (1955) : le satisficing par son inventeur, prix Nobel pour cela.
- Edward Thorp, « The Kelly Criterion in Blackjack, Sports Betting, and the Stock Market » : le meilleur exposé de Kelly, hypothèses incluses.
- Kahneman & Tversky, « Prospect Theory » (1979) : l'aversion aux pertes mesurée, le pont vers [[psychologie-du-retrait]].
- Dans ce livre : [[theorie-du-cycle-de-vie]] (le socle académique dont cette page est le mode d'emploi), [[ruine-et-probabilites]] (choisir son seuil), [[choisir-sa-strategie]] (le protocole appliqué aux règles de retrait), [[allocation-actions-obligations]] (le plateau), [[monte-carlo-forces-faiblesses]] (pourquoi tout modèle est faux, et comment décider quand même).
