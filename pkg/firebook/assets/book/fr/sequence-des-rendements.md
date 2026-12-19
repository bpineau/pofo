# Le risque de séquence : le vrai ennemi du retraité

Deux retraités partent avec le même million, le même portefeuille, le même retrait de 40 000 € indexé. Sur trente ans, leurs portefeuilles réalisent exactement le même rendement moyen.

L'un finit avec deux millions ; l'autre est ruiné à 78 ans. La seule différence : l'**ordre** dans lequel les mêmes rendements sont arrivés.

C'est le risque de séquence des rendements (sequence of returns risk), et c'est le concept central de tout ce livre. Il explique pourquoi le taux de retrait sûr est si bas au regard des rendements moyens. Il explique pourquoi les dix premières années de retraite dominent tout. Il explique enfin pourquoi la plupart des protections intelligentes sont en réalité des armes anti-séquence : trajectoires d'allocation glissantes (glidepaths), matelas de liquidités (buffers), flexibilité, revenus partiels. À la fin de cette page, vous saurez reconnaître ce risque, le mesurer sur votre propre plan, et vous connaîtrez la carte des parades.

::: cle L'asymétrie fondamentale
Sans retraits ni apports, l'ordre des rendements est indifférent : +30 % puis −20 % ou −20 % puis +30 % donnent le même capital (l'addition des logarithmes commute). Avec des retraits, l'ordre devient déterminant : chaque euro retiré pendant un creux est un euro vendu au pire prix, définitivement soustrait au rebond. Le retraité transforme des pertes temporaires en pertes permanentes, à hauteur exacte de ses retraits. Voilà pourquoi le même portefeuille est bien plus risqué en phase de retrait qu'en phase d'accumulation.
:::

::: figure sequence-risk
Deux retraités, même rendement moyen sur trente ans et retraits identiques : celui qui subit le krach tôt s'épuise, celui qui le subit tard survit. Seul l'ordre des rendements diffère.
:::

## Le mécanisme, sur un exemple qu'on n'oublie pas

Prenons trois années de rendements réels : +20 %, +10 %, −25 %. Moyenne géométrique : peu ou prou nulle (1,20 × 1,10 × 0,75 = 0,99, soit −0,3 % par an). Capital de départ : 1 000 000 €, retrait de 40 000 € en début de chaque année.

**Séquence favorable (le krach à la fin)** : +20 %, +10 %, −25 %.

| Année | Avant retrait | Après retrait | Rendement | Fin d'année |
|---|---|---|---|---|
| 1 | 1 000 000 | 960 000 | +20 % | 1 152 000 |
| 2 | 1 152 000 | 1 112 000 | +10 % | 1 223 200 |
| 3 | 1 223 200 | 1 183 200 | −25 % | 887 400 |

**Séquence défavorable (le krach d'abord)** : −25 %, +10 %, +20 %.

| Année | Avant retrait | Après retrait | Rendement | Fin d'année |
|---|---|---|---|---|
| 1 | 1 000 000 | 960 000 | −25 % | 720 000 |
| 2 | 720 000 | 680 000 | +10 % | 748 000 |
| 3 | 748 000 | 708 000 | +20 % | 849 600 |

Mêmes rendements, même moyenne, mêmes retraits : 887 400 € contre 849 600 €. Presque 38 000 € d'écart, un retrait annuel entier, en trois ans seulement. Dans l'histoire réelle, l'écart entre deux départs est encore plus brutal, comme entre les millésimes 1966 et 1982 aux États-Unis. Cette comparaison cumule certes deux effets, puisque le niveau de rendement sur trente ans diffère (+4,2 %/an réels pour 1966 contre +7,0 %/an pour 1982). Mais le premier n'est pas mort faute de rendement moyen : son portefeuille a composé à 4,2 % par an en réel, davantage que les 4 % qu'il retirait, et aurait tenu dans un ordre favorable. Sa ruine en 29e année (dans notre reconstruction 60/40 avec retrait en début d'année, contre 33 ans chez Bengen sur données annuelles Ibbotson 50/50) s'est jouée sur l'ordre, une première décennie à −1,2 % par an contre +11,5 % pour celle de 1982 ([[etude-trinity]]).

::: figure millesimes-1966-1982
Le même plan (1 M€, 40 k€ par an indexés sur l'inflation) déroulé sur le 60/40 américain réel, une fois à partir de 1966, une fois à partir de 1982, les deux courbes ramenées au jour du départ. Reconstruction du livre à partir du S&P 500, des Treasuries 5 ans et du CPI-U.
:::

Voici l'intuition à retenir. En début d'accumulation, un krach est une aubaine, car vous achetez bas pendant des années. À l'approche du départ, trois à cinq ans avant l'arrêt, la bascule a pourtant déjà commencé : quand le portefeuille atteint 15 à 25 fois vos dépenses annuelles, vos derniers versements ne compensent plus une chute de 35 %, et un krach tardif peut repousser votre départ de plusieurs années ([[les-trois-phases]]). En retrait, l'effet devient irréversible, car vous vendez bas pendant des années. Le même événement change de signe selon le sens et la taille relative des flux. C'est pourquoi votre glorieux historique d'épargnant, « j'ai traversé 2008 et 2020 sans broncher », ne prouve rien sur votre exposition de rentier. Vous étiez simplement du bon côté des flux.

Ajoutez une cousine souvent oubliée, la **séquence d'inflation**. Une poussée d'inflation de 8 % par an pendant les cinq premières années relève définitivement la base de tous les retraits futurs pendant les quarante années suivantes, alors que la même poussée survenue à l'année 28 n'alourdit plus que deux retraits. La stagflation précoce cumule ainsi mauvaise séquence de marchés et mauvaise séquence des prix ([[inflation-et-taux-de-retrait]]).

## La fenêtre fragile : les dix premières années

Le risque de séquence n'est pas uniformément réparti dans le temps. Il se concentre massivement sur le début de la retraite, pour une raison mécanique. C'est là que le capital à protéger est le plus gros, que les retraits à venir sont les plus nombreux, et que la trajectoire a le plus d'années devant elle pour diverger. Un krach à l'année 25 d'une retraite de 30 ans est presque indolore : l'essentiel des retraits est derrière, et le capital requis pour finir est faible. Le même krach à l'année 2 gouverne tout le reste de la trajectoire.

La recherche (ERN volet 15 notamment, [[serie-ern]]) quantifie cette intuition : la corrélation entre le succès final d'un plan et les rendements réalisés est écrasante pour les 5 à 10 premières années, faible ensuite. En pratique, le sort d'une retraite de 40 ans se joue **à 70 % environ dans sa première décennie** (davantage dès que les années ne sont plus tirées indépendamment). L'analyse qui le montre se refait sur n'importe quel jeu de trajectoires simulées. Rangez les scénarios par le rendement réel de leurs dix premières années, puis regardez la distribution des issues finales dans chaque tranche. C'est la décomposition de la ruine par décennie décisive, et elle dit immédiatement si votre plan dépend du début ou de la moyenne.

::: figure importance-annees
La même analyse, poussée année par année plutôt que par tranches de dix ans : la part relative de l'influence linéaire de chaque année sur l'issue finale (R² univariés normalisés à 100 %). Les deux premières années pèsent un cinquième de ce total, la première décennie 71 %, les vingt dernières 6 % à elles toutes. Mesure faite sur le modèle central, avec un retrait rigide de 4 % sur quarante ans. Et comme ce modèle tire les années indépendamment, il sous-estime plutôt qu'il n'exagère.
:::


Trois conséquences pratiques découlent de cette concentration temporelle.

**1. La protection peut être temporaire.** Puisque le danger est concentré, les défenses coûteuses (allocations prudentes, buffers, revenus d'appoint) n'ont pas besoin d'être éternelles. Les concentrer sur la fenêtre fragile capte l'essentiel du bénéfice pour une fraction du coût. C'est le fondement des glidepaths « rising equity » de Pfau et Kitces ([[glidepaths]]) : partir prudent, puis remonter l'exposition actions à mesure que la fenêtre se referme.

**2. La date de départ est un paramètre de risque.** Partir au sommet d'un marché cher augmente la probabilité que la fenêtre fragile contienne le krach ([[valorisations-et-cape]]). C'est aussi ce qui rend le « one more year » partiellement rationnel dans un marché euphorique, et coûteux dans un marché déjà purgé ([[une-annee-de-plus]]).

**3. Les premières années d'un plan se surveillent différemment.** Un plan qui traverse sa première décennie sans accroc majeur a, statistiquement, pris une avance presque toujours décisive ; la surveillance peut s'espacer, sans s'éteindre, car une séquence adverse tardive reste possible, juste plus rare et moins profonde. Les seuils d'alerte utiles sont donc datés, pas uniformes ([[quand-s-inquieter]]).

::: science Mesurer le risque de séquence chez vous
Deux lectures rendent votre exposition visible, et un outil sérieux permet les deux. La première est la décomposition par décennie décisive décrite plus haut. Si les scénarios dont la première décennie tombe dans le pire quartile finissent presque tous ruinés, votre plan est un pari sur la séquence ; s'ils survivent abîmés, il est robuste. La seconde est la comparaison de deux modèles jumeaux. Un modèle central tire les années indépendamment. Un stress de séquence garde exactement la même moyenne de long terme, mais fait arriver les mauvaises années en grappes, à la façon des marchés baissiers persistants (chaînes de Markov). Le reste du plan est identique : retrait, allocation, horizon. L'écart de ruine entre les deux montre donc ce que coûte une séquence défavorable dans votre plan. Ce n'est pas une pure permutation (le stress rend aussi les mauvaises années un peu plus fortes), mais l'ordre de grandeur est le bon ([[rendre-monte-carlo-pertinent]]). Un écart faible signale un plan naturellement bien défendu, par un retrait bas, de la flexibilité ou des revenus. Un écart de plusieurs points signale que les parades ci-dessous méritent votre attention.
:::

## Pourquoi les moyennes vous mentent

Le risque de séquence explique un paradoxe qui déroute tous les débutants : comment un portefeuille « à 5 % réel de moyenne » ne peut-il soutenir que 3,5 % de retrait ? Ne devrait-on pas pouvoir retirer la moyenne, perpétuellement ?

Non, pour deux raisons qui s'empilent. La première est le frein de la volatilité (volatility drag). La croissance composée d'un portefeuille volatil est inférieure à sa moyenne arithmétique, d'environ la moitié de la variance ([[rendements-arithmetiques-geometriques]]). Un « 5 % de moyenne » assorti de 15 % de volatilité compose en réalité à ~3,9 %. La seconde raison est la séquence. Même le rendement géométrique n'est « retirable » que si les rendements arrivent régulièrement. Leur irrégularité, combinée à des retraits fixes, consomme une prime supplémentaire. Sur un long horizon et avec des retraits rigides, le taux de retrait sûr se retrouve donc sous le rendement géométrique espéré, lui-même inférieur à la moyenne arithmétique qu'affichent les brochures. Retenez la hiérarchie : **moyenne arithmétique > moyenne géométrique > taux de retrait soutenable**. Chaque marche coûte typiquement 0,5 à 1,5 point.

::: attention Le simulateur trop lisse
Tout modèle qui tire les années indépendamment (Monte-Carlo naïf, y compris le modèle Student-t central) sous-estime légèrement le risque de séquence : les vrais marchés font des grappes, des tendances, des décennies perdues, pas des tirages de loterie ([[pieges-des-simulateurs]]). C'est pourquoi un modèle central ne se lit jamais seul. Il se lit à côté d'un stress de séquence et d'un rééchantillonnage du siècle mondial, qui contiennent l'un et l'autre les enchaînements que le tirage indépendant efface ([[anarkulova-cederburg]], [[historique-vs-parametrique]]). La règle est nette : si votre plan n'est acceptable que sous le modèle central, il ne l'est pas ([[rendre-monte-carlo-pertinent]]).
:::

## La carte des parades

Chaque grande famille de protections du domaine est, au fond, une arme anti-séquence. Les voici en un tableau, avec leur mécanisme et le chapitre qui les traite.

| Parade | Mécanisme anti-séquence | Où c'est traité |
|---|---|---|
| Retrait initial plus bas | Réduit la ponction pendant un éventuel creux précoce | [[combien-il-vous-faut]] |
| Dépenses flexibles, garde-fous (guardrails) | Retire moins, précisément quand les prix sont bas | [[flexibilite-realite]], [[guardrails-morningstar]], [[guyton-klinger]] |
| Matelas de liquidités, compartiments (buckets) | Vend du cash plutôt que des actions au creux | [[cash-buffer]], [[strategie-buckets]], [[recharger-ou-pas]] |
| Glidepath (bond tent) | Réduit l'exposition actions pendant la fenêtre fragile seulement | [[glidepaths]] |
| Revenus partiels au début (Barista) | Réduit les retraits nets pendant la fenêtre fragile | [[retour-au-travail]], [[revenus-complementaires]] |
| Actifs défensifs décorrélés | Amortit la profondeur du creux lui-même | [[actifs-defensifs]], [[or-en-retrait]], [[managed-futures]] |
| Rente ou plancher garanti | Sort une partie des dépenses du jeu de la séquence | [[rentes-et-annuites]] |
| Départ conditionné aux valorisations | Évite d'ouvrir la fenêtre fragile au sommet | [[valorisations-et-cape]] |

Aucune parade n'est gratuite. Le retrait bas coûte des années de travail. Le cash et les rentes coûtent du rendement. La flexibilité coûte du confort, les revenus partiels coûtent de la liberté. Concevoir un plan ([[construire-son-plan]], [[choisir-sa-strategie]]), c'est acheter cette protection anti-séquence au meilleur prix pour votre situation. Un ménage au plancher de dépenses déjà haut achètera plutôt du matelas de liquidités et des revenus différés. Un ménage flexible achètera surtout une règle de retrait adaptative, la protection au meilleur rapport qualité-prix pour presque tout le monde.

::: exemple La même retraite, avec et sans parade
Plan de base : 1 M€, 60/40, 40 000 €/an rigides, 45 ans d'horizon ; ruine sous stress de séquence ~18 %. Variante A, garde-fous (coupe à 36 000 € dès que le taux de retrait courant dépasse 5 %) → ruine ~7 %. Variante B, 3 ans de dépenses en matelas de liquidités, consommé dans les creux et rechargé aux sommets → ruine ~12 %. Variante C, 12 000 €/an de revenus d'appoint les 8 premières années → ruine ~8 %. Variante A+C → ~3 %. Les chiffres exacts dépendent du modèle, testez les vôtres ; la hiérarchie, elle, se retrouve d'un modèle à l'autre : la flexibilité paie en premier, les revenus précoces ensuite, le matelas en appoint. Ces parades ne coûtent pourtant pas la même chose. A retire 4 000 € par an tant que le taux reste haut, parfois pendant des années ; C demande huit ans de travail d'appoint. Le bon choix dépend de celle que vous vivrez le mieux.
:::

## Trois malentendus à liquider

**« Le risque de séquence, c'est le risque de krach. »** Non. C'est le risque d'un krach ou d'une érosion **mal placés**. Le pire millésime américain n'est pas 1929 mais 1966 : pas de krach spectaculaire, quinze ans d'étouffement réel par l'inflation ([[etude-trinity]], [[inflation-et-taux-de-retrait]]). Les parades purement « anti-krach » (options, stop-loss) ratent ce mode de défaillance ; les parades anti-séquence (flexibilité, revenus, actifs réels) le couvrent.

**« Je suis passif et long terme, donc immunisé. »** L'immunité du passif ne vaut qu'en début d'accumulation, quand les versements pèsent plus lourd que le capital. Dès le premier retrait, vous êtes dans le jeu de la séquence, aussi passif soit le portefeuille. C'est le point aveugle classique de l'épargnant chevronné qui aborde la retraite avec les réflexes de l'accumulation ([[erreurs-classiques-fire]]).

**« La séquence est imprévisible, donc rien à faire. »** La séquence est imprévisible ; l'**exposition** à la séquence, elle, se mesure et se réduit, c'est tout l'objet du tableau ci-dessus. On ne prévoit pas la pluie, on construit un toit.

## L'essentiel à retenir

- Avec des retraits, l'ordre des rendements compte autant que leur moyenne : les pertes précoces deviennent permanentes à hauteur des retraits effectués pendant le creux.
- Le danger se concentre sur les 5-10 premières années : la « fenêtre fragile » ; un plan qui la traverse bien a statistiquement gagné.
- Hiérarchie à mémoriser, pour une longue retraite à retrait rigide : moyenne arithmétique > géométrique > taux soutenable ; les brochures vous vendent la première, vous vivez du troisième.
- Toutes les grandes protections du domaine sont des armes anti-séquence, chacune avec son coût ; la flexibilité encadrée offre le meilleur rapport protection/coût pour la plupart des plans.
- Mesurez votre exposition par deux lectures : la ruine décomposée selon le rendement de la première décennie, et l'écart entre un modèle central et son stress de séquence ; lisez ensuite [[ruine-et-probabilites]] pour interpréter les chiffres.

---

## Pour aller plus loin

- Early Retirement Now, SWR Series volets 14-15 (« Sequence of Return Risk ») : la démonstration que la séquence explique l'essentiel du résultat ; volet 53, le « Retiree-Saver Investment Pact », sur les expositions opposées de l'épargnant et du rentier ([[serie-ern]]).
- Pfau & Kitces, « Reducing Retirement Risk with a Rising Equity Glide Path », *Journal of Financial Planning*, 2014 : la parade par l'allocation ([[glidepaths]]).
- Moshe Milevsky, « Retirement Ruin and the Sequencing of Returns » : la formalisation actuarielle.
- Dans ce livre : [[les-maths-du-4-pourcent]] (la pénalité de séquence chiffrée, ~1,8 point dans la cascade du 4 %) et [[pourquoi-la-diversification-marche]] (la diversification comme remède au même risque).
- Toujours dans ce livre : [[regimes-de-marche]] (la persistance des marchés baissiers, la structure qu'imite un stress de séquence) et [[la-machine-pofo]] (cette mécanique telle que pofo l'implémente).
