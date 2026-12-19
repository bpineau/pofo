# Guyton-Klinger : les guardrails historiques, grandeur et limites

En 2006, le planificateur financier Jonathan Guyton et l'informaticien William Klinger publient la règle de retrait dynamique la plus influente jamais écrite. Leur jeu de « decision rules » (règles de décision) promettait de porter le taux de retrait initial à 5,2-5,6 %, contre le 4 % de Bengen, en échange de quelques ajustements du train de vie. Le succès fut immense. Le mot « guardrails » (garde-fous) est devenu le nom commun de toute une famille de stratégies, et la règle reste aujourd'hui l'une des plus utilisées par les conseillers américains.

Puis la recherche moderne, ERN en tête, a rouvert le capot et trouvé le vice caché. Dans les mauvais millésimes, les coupes se répètent année après année et le revenu s'enfonce de 30 à 45 % pendant des décennies. Le succès du portefeuille était acheté par un échec du train de vie, que les médianes de l'article original ne montraient pas. Cet article raconte les deux moitiés de l'histoire. D'abord les règles exactes, souvent citées mais rarement énoncées correctement. Puis les raisons de leur puissance apparente, la pathologie précise et sa démonstration. Enfin les correctifs modernes (le plancher, les bandes resserrées, la descendance Kitces-Tharp-Morningstar) et les paramètres défendables si vous décidez de l'adopter.

::: cle Le principe en une phrase
Guyton-Klinger est un retrait fixe indexé qui se surveille lui-même. Tant que le taux de retrait courant (retrait / portefeuille) reste dans un corridor de ±20 % autour du taux initial, on vit comme sous Bengen. S'il sort par le haut (ce que la règle appelle le garde-fou bas, puisque le portefeuille a trop baissé et que la dépense est rabotée), on coupe le retrait de 10 %. S'il sort par le bas, c'est que le portefeuille s'est envolé, et on l'augmente de 10 %. La grandeur du procédé est de transformer une flexibilité vague (« je ferai attention si ça va mal ») en mécanique écrite. Sa limite est que rien ne borne le **nombre** de coupes.
:::

::: admin Mode d'emploi
- **Ce qu'on mesure bouge, les seuils ne bougent pas.** C'est la subtilité de la règle, et la source de presque toutes les répliques ratées. On recalcule chaque année le taux **courant**, retrait prévu de l'année divisé par le portefeuille du jour, et on le compare à deux seuils fixés une fois pour toutes au départ, 1,2 × taux initial et 0,8 × taux initial. L'ajustement de ±10 % s'applique ensuite au **retrait courant**, pas au retrait initial, si bien que les coupes se composent : deux coupes font −19 %, trois font −27 %.
- **Traduction physique de la bande.** ±20 % de taux n'est pas parlant. À dépense réelle inchangée, le garde-fou bas se déclenche quand le portefeuille réel est tombé à 83 % de sa valeur de départ, et le haut quand il est monté à 125 %. C'est la vraie grandeur que la règle surveille, et c'est sur celle-là qu'il faut se faire une opinion.
- **Indexation.** Le montant se réindexe chaque année sur l'IPC, sauf l'année qui suit un rendement négatif du portefeuille lorsque le taux courant dépasse le taux initial (règle 2). La version de 2004 plafonnait l'indexation à 6 % par an ; celle de 2006 abandonne ce plafond.
- **Fréquence.** Annuelle, à date fixe. La date n'est pas neutre : avec une règle à seuils, deux ménages identiques qui contrôlent à deux mois d'écart ne prennent pas les mêmes décisions, et l'écart se mesure ([[revue-annuelle]]).
- **Les seuils ne sont pas dérivés, ils sont calibrés.** L'article de 2006 ne justifie nulle part le 20 % ni le 10 %. Ce sont les valeurs retenues après simulation sur les données 1928-2004 et 1973-2004, trois allocations, horizons de 40 ans. Elles se déplacent donc légitimement : bande de ±15 % à ±25 %, ajustements de 5 à 10 %, la recherche penchant pour des marches plus petites et plus fréquentes.
- **Plancher.** Indispensable, et ce n'est pas une option de confort : sans lui, le nombre de coupes n'est borné par rien, ce qui est exactement la pathologie décrite plus bas. Valeur de planification, 75-80 % du retrait initial.
- **De tête.** Si retrait / portefeuille > 1,2 × taux initial, retrait × 0,9 sans descendre sous le plancher. Si < 0,8 × taux initial, retrait × 1,1. Sinon, rien.
:::

## Les règles exactes, pour une fois

L'article de 2006 (« Decision Rules and Maximum Initial Withdrawal Rates ») définit quatre règles, presque toujours tronquées dans les citations. Les voici complètes, car les détails font la stratégie.

**1. La règle de gestion du portefeuille (Portfolio Management Rule).** C'est l'ordre des ventes. On finance le retrait d'abord par les surpondérations des classes qui ont surperformé, puis par le cash et les obligations. On ne vend pas d'actions après une année où elles ont baissé, tant que le cash et les obligations suffisent : leurs ventes attendent la récupération, tandis que les obligations et le cash font le pont. C'est un petit buffer procédural intégré ([[cash-buffer]]), souvent oublié quand on réplique la stratégie, et une partie du bénéfice mesuré vient de là.

**2. La règle de retrait (Withdrawal Rule).** L'indexation sur l'inflation est sautée, sans rattrapage ultérieur, les années qui suivent un rendement nominal négatif du portefeuille, si le taux de retrait courant dépasse le taux initial. C'est exactement le « gel après année rouge » ([[retrait-fixe-bengen]]), en version conditionnelle. La version de 2004 plafonnait l'indexation à 6 % par an ; celle de 2006 abandonne ce plafond.

**3. La règle de préservation du capital (Capital Preservation Rule), le garde-fou bas.** Quand le taux de retrait courant sort par le haut en dépassant 120 % du taux initial (par exemple un taux initial de 5 %, courant supérieur à 6 %), le retrait est coupé de 10 % pour protéger le capital. Elle ne s'applique plus dans les quinze dernières années de l'horizon. Couper à 82 ans pour protéger un portefeuille qui n'a plus que dix ans à tenir n'aurait pas de sens.

**4. La règle de prospérité (Prosperity Rule), le garde-fou haut.** Si le taux courant descend sous 80 % du taux initial, c'est que le portefeuille s'est envolé, et le retrait est augmenté de 10 %. C'est la sœur du cliquet de Kitces, mais réversible : une coupe future pourra reprendre la hausse.

L'ensemble est cohérent et exécutable. Chaque 1er janvier, un ratio à calculer, trois comparaisons, au plus un ajustement de ±10 %. La promesse chiffrée de l'article était forte. Avec ces règles, un portefeuille à 65 % d'actions soutenait un taux initial de 5,2-5,6 % avec 99 % de « succès » sur 40 ans. C'est un point et demi de mieux que Bengen, soit un multiple de 18-19x au lieu de 25x ([[combien-il-vous-faut]]). On comprend l'enthousiasme : en apparence, cinq ans de travail économisés.

## Pourquoi ça semblait si fort, et où est le vice

D'où vient ce point et demi « gratuit » ? De trois sources, très inégalement avouables. La première est légitime, mais sa mécanique est souvent mal attribuée : les analyses d'ERN (volets 9-10) montrent que la règle 1 (l'ordre des ventes) n'apporte presque aucun gain statistique face à un simple rééquilibrage périodique vers les poids cibles ; l'essentiel des 0,3 à 0,5 point gagnés provient de la règle 2 (le gel d'indexation sans rattrapage), douce en inflation basse mais qui ampute sèchement le pouvoir d'achat dans les années 1970. La deuxième est un artefact d'époque. Les simulations de 2006 portaient sur des données américaines favorables et sur un horizon de 40 ans au plus ([[pieges-des-simulateurs]]). La troisième est le vice de construction, et il faut le regarder en face. Le « succès » de l'article mesure la survie du portefeuille et le pouvoir d'achat médian, pas le sort des ménages malchanceux, et les coupes de la règle 3 sont **illimitées en nombre**.

Déroulons la pathologie sur le millésime type ([[etude-trinity]], 1966). Le régime hostile s'installe ([[regimes-de-marche]]). Le portefeuille baisse, le taux courant franchit 120 % du taux initial, et la coupe de 10 % tombe. L'année suivante, le portefeuille a encore baissé, car les marchés baissiers persistent. Le taux courant re-franchit le seuil, donc nouvelle coupe. Et ainsi de suite.

Dans les simulations d'ERN (volets 9-10 de la série, [[serie-ern]]), les départs de 1966-1969 sous Guyton-Klinger subissent des cascades de coupes qui amènent le revenu réel à −35 à −45 % du niveau initial, et l'y maintiennent pendant dix à vingt ans. Le portefeuille, lui, survit magnifiquement. Et c'est précisément parce que le retraité a été mis à la diète pendant deux décennies. Le taux de succès affiche 99 % ; la vie vécue affiche une génération de vaches maigres. L'asymétrie psychologique est cruelle. Chaque coupe de 10 % arrive après une année de baisse, au moment où le moral est le plus bas, et la règle de prospérité ne rend les hausses que des années plus tard.

::: figure gk-cascade-1966
La pathologie, simulée sur le millésime 1966 (horizon 30 ans, règles 3 et 4 appliquées sans suspension dans les quinze dernières années) avec un taux initial pourtant raisonnable de 4,3 %. Sans plancher, huit coupes de 10 % s'enchaînent au fil des franchissements (0,9 puissance 8 = −57 %) et le revenu réel finit à 18,5 k€, où il reste quatre ans avant de remonter lentement. Avec un plancher à 78 % du niveau initial, la descente s'arrête à 33,5 k€ et le ménage y passe la traversée. Le capital, lui, s'en sort largement préservé : 886 k€ réels en fin de parcours sur 1 M€ de départ sans plancher, contre 313 k€ avec plancher. **Le taux de succès mesurait la survie du portefeuille, pas celle du train de vie.**
:::

La conclusion de la recherche moderne n'est pas « Guyton-Klinger ne marche pas ». C'est que son chiffre de ruine n'est pas comparable à celui d'une règle fixe. Une ruine de 1 % sous GK signifie « même en coupant sans limite, 1 % des scénarios s'épuisent ». C'est un tout autre événement, bien plus grave, qu'une ruine de 5 % sous Bengen. Comparer les deux taux d'échec sans lire le revenu servi est le contresens de toute cette partie ([[panorama-strategies-retrait]]). D'où une exigence simple envers votre outil, quel qu'il soit. Dès qu'une règle dynamique est active, la ruine ne suffit plus, et il faut lire à côté la distribution des dépenses réellement servies année par année. Un simulateur qui ne rend qu'un taux de succès pour une règle à coupes illimitées vous cache la moitié du résultat ([[pieges-des-simulateurs]]).

::: attention Le taux initial était le vrai coupable
La pathologie est aggravée par un choix marketing de l'article original : le taux initial de 5,2-5,6 %. Partir aussi haut, c'est ponctionner davantage le capital dès le départ, et la première décennie médiocre suffit à déclencher la cascade. Avec un taux initial de 4-4,5 %, les mêmes règles coupent moins souvent, sans être à l'abri : la figure ci-dessus, à 4,3 %, montre huit coupes en cascade sur le millésime 1966. La leçon vaut pour toutes les règles flexibles. La flexibilité permet de partir un peu plus haut que Bengen, pas un point et demi plus haut ([[flexibilite-realite]]). Celui qui consomme d'avance tout le bénéfice de sa flexibilité n'a plus de flexibilité, seulement un programme d'austérité différée.
:::

## Les correctifs modernes : borner la descente

La postérité a réparé Guyton-Klinger de trois façons, du simple correctif au remplacement complet.

**Le plancher (le correctif indispensable).** Il interdit aux coupes de pousser le revenu sous un pourcentage du niveau initial. La valeur de planification courante est 75-80 %, à caler sur votre plancher réel une fois établi ([[combien-il-vous-faut]]). L'effet est net : la descente est bornée à −20-25 %. Sa durée, elle, ne l'est pas, et un mauvais millésime peut laisser le ménage des années au plancher. La contrepartie est honnête et inévitable. Borner la descente recrée de la ruine : si le plancher lui-même est insoutenable dans un scénario, le portefeuille s'épuise. Le chiffre de ruine redevient alors un vrai chiffre, comparable, et c'est très bien ainsi.

Retenez que le plancher n'est pas une règle de plus posée par-dessus les guardrails, mais un paramètre de la règle elle-même. Une politique de dépense guardrails complète se décrit par quatre nombres et non deux : le taux initial, la largeur du corridor, la taille de l'ajustement et le plancher. Un outil qui n'expose pas le quatrième ne simule pas la règle que vous appliquerez vraiment.

**Les bandes et les doses.** Deuxième famille de réglages : resserrer ou desserrer le corridor (±20 % en standard) et la taille des ajustements (±10 %). Des bandes plus étroites déclenchent des ajustements plus fréquents ; pour qu'ils soient aussi plus petits, il faut réduire la dose. Des coupes plus petites (5 %) mais répétées font moins mal que des coupes de 10 % espacées. Beaucoup de praticiens préfèrent des ajustements plus fréquents et plus doux, qui rapprochent la règle d'un lissage continu ([[pourcentage-fixe]], règle de Yale).

**La descendance : les guardrails par risque.** C'est le remplacement conceptuel, dû à Kitces et Derek Tharp, puis industrialisé par Morningstar. Au lieu de surveiller le taux de retrait courant, un thermomètre grossier qui ignore l'horizon restant et les pensions à venir, on surveille la probabilité de succès recalculée du plan, et on ajuste quand elle sort de son corridor. Même architecture, mais un indicateur bien meilleur. Un taux courant de 6 % à 80 ans avec pension n'a rien d'alarmant, le même à 52 ans est grave. Pour un retraité précoce français, l'aveuglement du ratio de 2006 produit un double contresens : la règle peut déclencher des coupes injustifiées trois ans avant l'ouverture de la pension (alors que le pont est presque franchi), puis distribuer une pluie de hausses artificielles le jour où la pension réduit soudain le prélèvement sur le portefeuille et fait plonger le taux courant sous 80 %. Le guardrail par risque évite les deux pièges. C'est l'état de l'art de la famille, et il a son article ([[guardrails-morningstar]]).

## Si vous l'utilisez : les paramètres défendables

Certains plans FIRE longs retiennent malgré tout la version 2006, pour une bonne raison. Elle se calcule à la main, là où le guardrail par risque oblige à relancer un simulateur à chaque revue ([[guardrails-morningstar]]). Voici alors la configuration que soutient la littérature post-ERN :

- **Taux initial de 4 à 4,5 %**, pas 5,5. La flexibilité achète environ 0,5 point au-dessus du fixe équivalent, pas davantage ([[flexibilite-realite]]).
- **Corridor ±20 %, ajustements de 10 %** (le standard), ou ±15 %/5 % pour la version douce.
- **Plancher à 75-80 % du retrait initial**, aligné sur votre plancher réel : non négociable.
- **Gel d'indexation après année rouge et ordre des ventes** (règles 1-2) : gardez-les, c'est la partie gratuite.
- **Suspension des coupes en toute fin d'horizon** (l'article original le prévoyait) et dès que la pension couvre le plancher ([[revenus-complementaires]]).
- **La revue est annuelle, à date fixe** : la règle se calcule le 1er janvier, pas à chaque frayeur ([[revue-annuelle]]).

::: exemple La cascade, avec et sans plancher
Plan : 1,3 M€, taux initial 4,3 % (55 900 €), corridor ±20 % (seuils à 3,44 % et 5,16 %), coupes de 10 %. Un régime hostile s'installe, et le portefeuille réel glisse à 950 000 € en trois ans. Année 3, le taux courant atteint 5,9 %, au-dessus de 5,16 % → coupe à 50 300 €. Années 4-5, le marché baissier persiste et deux nouvelles coupes tombent → 40 700 € (−27 %). Sans plancher, un scénario de type 1966 continuerait : cinq coupes ramènent déjà le revenu réel (hors gel d'indexation) à environ 33 000 € (−41 %) pendant une décennie, et l'enchaînement complet jusqu'à huit coupes ou l'ajout des gels d'indexation l'enfoncent encore davantage en pouvoir d'achat. Avec un plancher à 78 % (43 600 €), la troisième coupe s'arrête au plancher. Le revenu passe alors la traversée à −22 %, et la ruine du plan remonte d'environ 1 % à environ 4 %. C'est le prix, honnête et visible, d'avoir refusé la diète illimitée. Refaites ce calcul sur votre propre plan, en faisant varier le seul plancher. Lisez le résultat sur le revenu servi année par année autant que sur la ruine, sinon la variante sans plancher gagnera toujours.
:::

## L'essentiel à retenir

- Les quatre règles de 2006 : ordre des ventes, gel d'indexation conditionnel, coupe de 10 % quand le taux courant dépasse 120 % de l'initial, hausse de 10 % sous 80 %. C'est une mécanique exécutable qui a inventé les guardrails.
- La promesse (5,2-5,6 % initial, 99 % de succès) reposait sur un vice : des coupes illimitées dont les mauvais millésimes abusent, jusqu'à un revenu réel amputé de 35 à 45 % pendant des décennies. Le taux de succès de GK ne se compare jamais à celui d'une règle fixe sans lire le revenu servi.
- Les correctifs : un plancher à 75-80 % (qui recrée de la ruine honnête, c'est le but), des ajustements plus doux et plus fréquents, et, en remplacement conceptuel, les guardrails par risque de Kitces-Tharp-Morningstar ([[guardrails-morningstar]]).
- Paramètres défendables aujourd'hui : taux initial 4-4,5 %, corridor ±20 %, coupes 10 %, plancher aligné sur le plancher réel, gel d'indexation conservé, revue annuelle à date fixe.
- Pour la simuler honnêtement, il faut un outil qui accepte les quatre paramètres, plancher compris, et qui restitue les dépenses servies autant que la ruine. Jugez sur la vie vécue et sur l'arbitrage entre revenu et risque, jamais sur le seul taux de succès.

---

## Pour aller plus loin

- Guyton & Klinger, « Decision Rules and Maximum Initial Withdrawal Rates », *Journal of Financial Planning*, 2006 : l'article original (lisible, et instructif à relire en connaissant la suite).
- Early Retirement Now, volets 9-10 : la démonstration de la pathologie, simulations à l'appui ([[serie-ern]]).
- Kitces & Tharp, « The Extraordinary Upside Potential Of Sequence Of Return Risk In Retirement » et les publications guardrails de [kitces.com](https://www.kitces.com) : la descendance par risque.
- Dans ce livre : [[guardrails-morningstar]] (l'état de l'art de la famille), [[plancher-plafond]] (l'autre voie du corridor), [[flexibilite-realite]] (ce que la flexibilité peut vraiment acheter).
