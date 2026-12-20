# Les obligations en retrait : types, durée, rôle exact

Les obligations sont l'actif le plus mal compris du patrimoine français. On les croit sûres, et 2022 a détruit cette croyance. L'aggregate euro a perdu 17 %, les longues 30 % et plus, pire que les actions. On les croit compliquées, alors que leur mécanique tient en deux idées. Et on leur demande un métier, rapporter, qui n'est pas le leur dans un plan de retrait. Cet article remet tout à plat. D'abord la mécanique minimale mais suffisante : le prix et les taux, la duration comme unité de risque et d'horizon, la courbe des taux, le rendement à l'échéance comme seule espérance honnête, et ce que le véhicule change. Ensuite le bestiaire émetteur par émetteur, puis ce que chaque espèce encaisse sous déflation et sous inflation. Viennent les trois services qu'un rentier attend de sa poche obligataire, l'histoire décisive de la corrélation actions-obligations et la leçon complète de 2022. Enfin les quatre décisions concrètes et le cas particulier français du fonds euros, un substitut obligataire aux propriétés uniques dans les deux sens.

À la fin, votre poche obligataire aura un cahier des charges écrit, au lieu d'être « le reste » du portefeuille.

::: cle Les deux idées qui suffisent
Un. Le prix d'une obligation varie **en sens inverse** des taux, proportionnellement à sa **duration** (durée moyenne pondérée des flux). Un taux qui monte d'un point fait baisser le prix d'environ la duration en pourcentage. Une obligation de duration 15 perd donc à peu près 15 % quand les taux montent d'un point, et voilà tout 2022. Deux. Le rendement à l'échéance (YTM) affiché aujourd'hui est la meilleure prévision du rendement total à l'horizon de la duration, hausses et baisses de prix comprises. Les obligations sont la seule classe d'actifs dont l'espérance est lisible sur l'étiquette ([[rendements-attendus]]). Tout le reste, fonds contre titres, « tenir à échéance » et ainsi de suite, découle de ces deux idées.
:::

## La mécanique, sans excès

**Prix, maturité et duration.** Une obligation est un prêt coté. Un émetteur, État ou entreprise, emprunte un montant (le pair), verse un loyer annuel fixé d'avance (le coupon) et rembourse à une date connue, la **maturité**. Quand les taux de marché montent, ces flux fixes anciens valent moins, donc le prix baisse. Il baisse exactement de ce qu'il faut pour ramener le rendement de l'acheteur au taux du jour.

La **duration** est la durée moyenne pondérée de tous les flux, coupons compris, et c'est elle qui mesure cette sensibilité. Comme les coupons rendent une partie de l'argent en route, ils raccourcissent la duration sous la maturité. Une obligation 10 ans à coupon 4 % vit ainsi autour d'une duration de 8. Par grande catégorie, la duration tourne autour de 2 pour un fonds court terme, environ 7 pour l'aggregate standard, et entre 15 et 20 pour les fonds d'État longs. À l'extrême, le zéro-coupon ne verse rien avant l'échéance, et sa duration égale sa maturité.

La duration est aussi, à peu près, l'horizon au bout duquel un choc de taux unique survenu au départ s'efface. Détenu pendant environ sa duration en années, un fonds obligataire rattrape à peu près son YTM d'achat, car les coupons réinvestis aux nouveaux taux compensent la baisse de prix initiale. En revanche, pour un fonds roulant qui maintient une duration constante, un choc survenu en cours de route réclame de nouveau une duration complète pour se résorber. D'où une règle de cohérence fondamentale : la duration de la poche doit rester inférieure ou égale à l'horizon de son usage pour un titre détenu à échéance. Pour un fonds roulant à duration constante finançant un passif daté, sa duration doit idéalement rester inférieure ou égale à la moitié de cet horizon (environ D ≤ H/2). De l'argent destiné aux retraits des trois prochaines années placé en duration 15 est une spéculation sur les taux, pas une réserve.

::: figure duration-choc
Un même point de taux, cinq douleurs différentes. Le prix bouge d'environ la duration pour chaque point de variation des taux, dans les deux sens. Le monétaire ne sent presque rien, l'aggregate encaisse ±7 %, le zéro-coupon 30 ans ±29 %. Choisir sa duration, c'est régler ce curseur, pas prévoir les taux.
:::

**La courbe des taux.** Alignez les YTM d'un même émetteur, de 3 mois à 30 ans, et vous obtenez la courbe des taux. Sa forme normale est croissante, car le long paie une **prime de terme** (term premium), le dédommagement de l'immobilisation et du risque de taux, historiquement 1 à 2 points sur le très long ([[primes-de-risque]]). Elle s'aplatit ou s'inverse quand le marché anticipe des baisses de taux. Pour un rentier, la courbe est une grille tarifaire : maturité par maturité, elle affiche le prix exact auquel vous vendez la tranquillité de la duration courte.

**Fonds contre titres en direct : ce qui est identique et ce qui diffère.** « Je tiens ma ligne à échéance, donc je ne perds jamais » est l'illusion la plus tenace. Tenir à échéance verrouille le rendement nominal promis. Si les taux ont monté, vous encaissez la même perte que le fonds, sous forme de coût d'opportunité. Vous touchez 2 % quand le marché en sert 4, au lieu d'une baisse de prix affichée. Pour une même position, la richesse finale est identique, seule la comptabilité change. En revanche, comparer un titre conservé à terme à un fonds roulant n'est plus un faux débat. Comme le fonds renouvelle ses obligations pour garder une duration constante, il peut finir en dessous du titre détenu à échéance si les taux remontent en cours de route. Les deux outils sont donc légitimes pour deux usages distincts. Le fonds sert les poches permanentes, l'amortisseur du portefeuille que l'on rééquilibre. Le titre, ou le fonds à échéance comme les ETF « iBonds », sert les passifs datés. C'est le principe de l'échelle, traité dans [[echelle-obligataire]].

::: figure tenir-echeance
Un portefeuille obligataire à sept ans, un choc de deux points au douzième mois, et les deux comptabilités de la même position : le fonds valorise au marché et affiche aussitôt une baisse de 11 %, le titre détenu à échéance reste au coût amorti et n'affiche rien, mais sert 2 % quand le marché en donne 4. La bande entre les deux courbes est la même perte, sous ses deux noms. À l'échéance, les deux comptabilités de cette même position donnent le même nombre.
:::

**ETF roulant, fonds à échéance, zéro-coupon : le véhicule change la donne.** Un ETF obligataire classique détient des centaines de lignes et les renouvelle en continu pour rester dans sa tranche de maturités. Sa duration reste donc à peu près **constante** : le fonds « 7-10 ans » sera encore un 7-10 ans dans vingt ans. Sur une courbe croissante, ce fonds ajoute, à courbe inchangée, un petit supplément de **roll-down**, c'est-à-dire la plus-value du titre qui glisse le long de la courbe en vieillissant. Si les taux montent autant que le marché l'anticipait, ce gain est toutefois absorbé.

Les ETF à maturité datée, comme les « iBonds » et leurs équivalents, font l'inverse. Ils détiennent un panier qui expire la même année puis se liquident, si bien que leur duration fond jusqu'à zéro. Ce format est le barreau naturel d'une échelle.

Le **zéro-coupon**, enfin, ne verse aucun coupon avant le remboursement final. Son rendement d'achat est donc verrouillé sans risque de réinvestissement des coupons, et sa duration égale sa maturité. Pour un titre à 30 ans, un point de taux déplace le prix d'environ 29 %. Ce n'est qu'une moyenne, car l'effet n'est pas symétrique. En partant d'un taux de 3 %, le prix gagne environ 34 % si les taux baissent d'un point, et n'en perd que 25 % s'ils montent d'autant : c'est la convexité. Le zéro-coupon sert soit à adosser une dépense datée sans rien réinvestir, soit à concentrer l'assurance-déflation au maximum par euro investi ([[portefeuilles-tous-temps]]). En contre-emploi, chercher du rendement avec des STRIPS longs (des Treasuries américains ou des OAT françaises démembrés en zéros) a coûté −40 à −50 % en 2022. En UCITS, l'offre en zéros purs est quasi inexistante, et la duration très longue s'achète via les ETF d'État 25 ans et plus, de duration 18 à 20.

::: figure duration-vehicules
La duration restante est la durée moyenne pondérée des flux encore à recevoir, c'est-à-dire la sensibilité du prix aux taux. L'ETF roulant renouvelle sa tranche et garde la sienne pour toujours, alors que le fonds daté et le zéro-coupon la voient fondre jusqu'à zéro le jour où ils rendent le capital (arithmétique pure, coupon et rendement posés à 3 %, duration relevée chaque année après le coupon).
:::

## Le bestiaire, émetteur par émetteur

Tout rendement obligataire s'assemble à partir de quatre briques : le taux réel sans risque, l'inflation anticipée, la prime de terme (qui croît avec la maturité) et la **prime de crédit** (le spread, qui paie le risque de défaut). Chaque espèce les dose différemment.

**Les souveraines du cœur.** Le Bund allemand est l'étalon sans risque de la zone euro. L'OAT française paie quelques dixièmes de plus, le spread France-Allemagne reflétant un risque budgétaire et politique résiduel, tandis que le Treasury américain et le gilt britannique jouent le même rôle dans leurs devises. Ce sont les refuges : quand la récession ou la panique frappe, l'argent va là. Dans la zone 2024-2026, le 10 ans du cœur euro rapporte environ 1 à 1,5 % réel.

**Les souveraines à spread.** Le BTP italien, et dans une moindre mesure les dettes espagnole et portugaise, glissent du crédit dans le souverain. Le supplément, de 0,5 à 2 points selon les années, rémunère un risque bien réel, illustré en 2011-2012 quand les dettes périphériques décrochaient en pleine crise au lieu d'amortir.

Attention dès lors à la composition des grands ETF « État zone euro » pondérés par la dette émise. Ils concentrent près de la moitié de l'encours sur deux pays seulement, environ 25 % de France et 23 % d'Italie, loin du profil pur d'un Bund allemand AAA. L'aggregate euro contient mécaniquement de ces souveraines à spread, ce qui reste acceptable, mais qui cherche un amortisseur souverain maximal en crise peut préférer un indice limité aux signatures AAA-AA, au prix d'un rendement un peu moindre.

**Les indexées.** TIPS américains, OATi et OAT€i françaises : le contrat est écrit en réel, principal et coupons suivent l'indice des prix, et le rendement affiché est un taux réel garanti à l'échéance. C'est le seul type qui couvre l'inflation par surprise, détaillé dans [[obligations-indexees]].

**Le crédit investment grade.** Les obligations d'entreprises bien notées (BBB− et au-dessus) paient le souverain plus 0,8 à 1,5 point de spread. Ce supplément est conditionnel : le spread s'écarte dans les récessions, exactement quand les actions baissent. L'investment grade amortit donc moins bien que l'État et reste un complément modéré, jamais le cœur.

**Le high yield et les exotiques.** Sous BBB−, le spread brut du high yield (les obligations à haut rendement) grimpe à 3-5 points, mais les défauts en reprennent une bonne part et la corrélation aux actions monte vers 0,7 en crise. C'est une position actions déguisée, jamais une brique défensive ([[faux-actifs-defensifs]]). Même verdict pour la dette émergente et pour les subordonnées bancaires (CoCos). À l'inverse, les supranationaux (BEI) et les agences (KfW) sont des quasi-souverains AAA parfaitement fréquentables.

| Espèce | Exemples | Taux ou spread | En crise |
|---|---|---|---|
| Souveraines du cœur | Bund, OAT, Treasury, gilt | 1 à 1,5 % réel (10 ans cœur euro, 2024-2026) | Refuge |
| Souveraines à spread | BTP italien, Espagne, Portugal | +0,5 à 2 pts sur le cœur (selon les années) | Décroche (2011-2012) |
| Indexées inflation | TIPS, OATi, OAT€i | Taux réel garanti à l'échéance | Protège en choc d'inflation, fragile en panique |
| Crédit investment grade | Entreprises (BBB− et au-dessus) | +0,8 à 1,5 pt sur le souverain | Amortit moins bien |
| High yield et exotiques | Sous BBB−, émergent, CoCos | +3 à 5 pts avant défauts | Baisse avec les actions (corrélation ~0,7) |

::: figure obligations-rendements
Ce que chaque espèce paie, en réel et en ordres de grandeur (zone 2024-2026, [[rendements-attendus]]). De haut en bas, on ajoute d'abord de la duration (la prime de terme), puis du crédit (le spread). Chaque cran de rendement se paie, en risque de taux d'abord, en corrélation aux actions ensuite. Les fourchettes hautes ne sont jamais gratuites.
:::

## Inflation, déflation : ce que chaque espèce encaisse

Deux chocs types organisent tout le comportement obligataire ([[regimes-de-marche]]). Le **choc déflationniste** d'abord, comme en 2008 ou en 2020 : les banques centrales baissent les taux, et les nominales de qualité gagnent à proportion de leur duration (+8 % pour l'aggregate euro en 2008, +25 % et plus pour les longues américaines). Le crédit fait le chemin inverse : les spreads s'écartent et le high yield a perdu environ 25 % en 2008, avec les actions. Les indexées subissent un trou d'air temporaire en panique de liquidité. À l'automne 2008, les taux réels des TIPS américains ont ainsi brièvement flambé, faisant reculer les fonds de TIPS avant leur rebond fin 2008 et en 2009 ; sur l'ensemble de l'épisode, les indexées restent toutefois plus neutres que les nominales longues.

Le **choc d'inflation** ensuite (1973 ou 2022) : les taux montent, et chaque nominale perd sa duration multipliée par la hausse. La courte dispose d'une sortie de secours grâce au renouvellement rapide de ses titres aux nouveaux taux ; la longue encaisse tout (−30 à −40 % pour les durations 15 et plus en 2022) puis met des années à se refaire en réel. Seule l'indexée courte traverse sans décrochage majeur ([[obligations-indexees]]), tandis que le crédit cumule duration et risque récessif. Aucune espèce ne gagne dans les deux chocs : la duration longue est une assurance-déflation, l'indexée une assurance-inflation, la courte un compromis qui survit aux deux.

::: figure obligations-regimes
Cinq espèces, deux chocs, aucun gagnant double (rendements réels stylisés sur l'année du choc, 2008 pour la déflation, 2022 pour l'inflation). Les nominales longues brillent en déflation et sombrent en choc de taux. Les indexées courtes protègent le pouvoir d'achat sur un régime inflationniste, même si une hausse brutale des taux réels les entame temporairement sur une seule année. Le crédit perd des deux côtés, par le spread en récession, par la duration en inflation.
:::


## Les trois services, et leurs conditions de fonctionnement

La poche obligataire d'un rentier rend trois services ([[allocation-actions-obligations]]), et chacun a ses conditions de régime ([[regimes-de-marche]]).

**Service 1 : amortir les krachs d'actions.** Il fonctionne quand le krach est un choc de croissance, récession ou panique. Les banques centrales baissent les taux et les obligations montent. Ce fut le cas en 2000-2002, en 2020 et en 2008 : cette année-là, pendant que les actions perdaient environ 40 %, l'aggregate euro gagnait 8 % et les longues euro entre 5 et 13 % selon le segment. Il casse quand le choc est d'inflation. Les taux montent et les obligations baissent avec les actions, comme en 1973-74 et en 2022. Le service est donc conditionnel au régime, et sa puissance croît avec la duration. D'où la dose d'obligations longues comme assurance-déflation explicite ([[actifs-defensifs]]).

**Service 2 : financer les retraits pendant les creux.** C'est le service logistique. Pendant que les actions récupèrent, ce qui prend de 1 à 7 ans ([[regimes-de-marche]]), les retraits se prélèvent sur la poche obligataire, stable ou en hausse. C'est le prélèvement-rééquilibrage ([[retrait-fixe-bengen]]), et la vraie mécanique derrière l'intuition des buckets ([[strategie-buckets]]). Il exige de la qualité (voir plus bas) et une duration courte à intermédiaire, car la poche doit être stable au moment où on la consomme.

**Service 3 : borner la volatilité totale.** C'est le service statistique. Il ramène le drawdown du portefeuille dans la zone tenable par votre règle et par vos nerfs ([[allocation-actions-obligations]]). Il fonctionne par simple dilution, même quand la corrélation est défavorable, car une poche à volatilité 4 % dilue toujours une poche à 16 %. Mais il fonctionne deux fois mieux quand la corrélation est négative. Ce qui amène au paramètre central.

**La corrélation actions-obligations, une histoire en trois actes.** Avant 2000, elle était positive en moyenne. Le monde vivait sous la menace de l'inflation, et les mauvaises nouvelles d'inflation frappaient les deux actifs. De 2000 à 2021, elle est devenue négative. Le monde était désinflationniste, les mauvaises nouvelles étaient des chocs de croissance, bons pour les obligations. Ce fut l'âge d'or du 60/40, où l'obligation était l'assurance parfaite, et rémunérée. Depuis 2022, elle est redevenue positive par épisodes, au gré du régime d'inflation. La recherche a identifié le déterminant, à savoir le régime d'inflation lui-même. Quand l'inflation est basse et stable, la corrélation est négative ; quand elle est haute ou incertaine, elle est positive. La conséquence pratique est majeure. La qualité d'assurance de votre poche obligataire n'est pas une constante à recopier depuis les backtests 2000-2020. Elle dépend du monde. D'où les doublures de la table des défenses, or, linkers (obligations indexées sur l'inflation) et trend, pour les mondes où elle fait défaut ([[actifs-defensifs]]).

::: figure correl-sign
La corrélation glissante entre actions et obligations n'est pas une constante. Elle change de **signe** avec le régime d'inflation. Positive dans l'ère inflationniste des années 1970-80, elle devient nettement négative de 2000 à 2021, l'âge d'or du 60/40 où les obligations amortissaient les krachs. Puis elle repasse positive en 2022, quand actions et obligations tombent ensemble. La qualité d'assurance de la poche obligataire n'est donc pas acquise. Elle dépend du monde.
:::

::: attention 2022, l'année-leçon
Relisez 2022 avec la grille. Inflation à 8-10 % en zone euro, taux passés de −0,5 % à +3 % en dix-huit mois. La duration 7 a fait −17 %, la duration 15 et plus −30 à −40 %. Les actions ont perdu 15 à 20 % en même temps, signe d'une corrélation positive. Les linkers longs ont baissé aussi, car les taux réels montaient ([[obligations-indexees]]). Trois actifs seulement s'en sont mieux sortis. Le monétaire a vite relevé son rendement nominal avec la hausse des taux, même si son rendement réel est resté négatif en 2022, autour de −6 à −9 % en zone euro. L'or, stable puis au sommet, a fini proche de 0 % réel en France cette année-là. Seuls les managed futures ont franchement gagné, avec +20 à +30 % nominal en vendant la tendance baissière obligataire ([[managed-futures]]). Un retraité 60/40 « prudent » a vécu là sa pire année réelle du demi-siècle. Non par malchance, mais parce que sa poche défensive entière pariait sur un seul régime. Toute la doctrine de cette partie du livre, diversifier les défenses par régime, est la leçon de 2022. Elle coûtait un point d'espérance à mettre en œuvre en 2021 ; elle a coûté quinze points de portefeuille à ceux qui ne l'avaient pas fait.
:::

## Les quatre décisions de la poche

**1. La qualité : État et investment grade, point.** Le cœur reste l'État euro et les quasi-souverains. Le crédit investment grade est acceptable en dose modérée, car il apporte 0,5 à 1 point de rendement supplémentaire, une fois les défauts déduits, pour un surcroît limité de corrélation en crise. Le high yield ne rend aucun des trois services : c'est une position actions déguisée, sans même l'avantage fiscal du PEA puisqu'un fonds high yield loge en CTO au PFU de 31,4 % ([[actifs-defensifs]]). Pas de complaisance pour la complexité : dettes émergentes, subordonnées et CoCos restent hors du cahier des charges du rentier.

**2. La duration : par service, pas par vue de taux.** Chaque service impose son horizon, donc sa duration, et la grille de fin de chapitre les fixe brique par brique. Le gros du travail se fait en intermédiaire, le compromis entre l'amortisseur et le risque de taux, avec l'aggregate euro ou les fonds d'État 5-10 ans. La dose longue, elle, reste optionnelle et assumée ([[portefeuilles-tous-temps]]). La même règle décide de la poche prudente d'un glidepath, faite pour être dépensée dans les dix premières années de retraite ([[glidepaths]]). Ce qu'on ne fait pas, c'est piloter la duration sur des prévisions de taux. Le marché des taux est le plus efficient du monde, et votre vue n'y a pas d'avantage ([[pieges-des-simulateurs]] montre que le timing, partout, détruit de la valeur).

**3. La part indexée : 25 à 50 % de la poche.** Les linkers couvrent le service que les nominales ne rendent jamais, l'inflation par surprise. L'article qui leur est consacré détaille le véhicule et les pièges ([[obligations-indexees]]). La doctrine de partage est simple. Plus votre plancher est financé par le portefeuille, et donc plus la phase à découvert est longue, plus la part indexée monte.

**4. La devise : euro, ou couverte.** Le service obligataire est un service de stabilité. Une obligation américaine non couverte ajoute la volatilité de l'EUR/USD (8 à 10 %) par-dessus la sienne. Elle ne rend plus ni le service 2 ni le service 3. Règle simple : la poche obligataire en euros, ou couverte en euros. Dans un ETF « EUR hedged », la couverture ramène le rendement au taux court euro augmenté de la pente de la courbe étrangère, moins environ 0,2 à 0,3 % par an de friction. Sur une courbe normale, l'écart de taux courts est compensé par le rendement plus élevé de la dette étrangère. En revanche, lorsque la courbe américaine est fortement inversée, comme en 2023-2024, le coût de couverture absorbe davantage que le surplus de rendement long : un Treasury américain couvert en euros peut alors rapporter moins qu'un Bund, ou même que du monétaire euro. L'exposition devise du portefeuille se prend du côté actions, où elle amortit ([[diversification-internationale]]).

## Le fonds euros : l'exception française, à sa juste place

Le fonds euros d'assurance-vie est un objet unique au monde. C'est un portefeuille obligataire géré dont l'assureur garantit le capital par effet cliquet et lisse le rendement via ses réserves, la provision pour participation aux bénéfices (PPB). Cette garantie est intégrale sur les anciens contrats, mais souvent limitée à 97-99 % brut de frais de gestion sur les fonds euros récents. Ses vertus pour un rentier sont réelles : sa volatilité affichée nulle en fait le véhicule idéal du buffer ([[cash-buffer]]) et de la tranche courte, soit le service 2 sans aucun risque de prix. Le fonds euros profite aussi de la fiscalité douce de l'enveloppe à la sortie, même si les prélèvements sociaux de 17,2 % sont prélevés chaque année au fil de l'eau sur les intérêts crédités ([[enveloppes-francaises]]).

Ses limites sont symétriques. Le rendement suit les taux avec des années de retard, le temps que le stock obligataire de l'assureur tourne : en 2022-2024, les fonds euros ont ainsi servi 2 à 3 % quand le marché en offrait 3,5 à 4 %. Ce support n'a par ailleurs aucune convexité de crise et ne peut pas monter de 20 % dans une déflation, ce qui exclut le service 1 en version assurance.

Enfin, sa garantie repose sur l'assureur et sur un cadre réglementaire. Le fonds de garantie FGAP plafonne à 70 000 € par assureur et par assuré, et la loi Sapin 2 permet en théorie de suspendre les rachats en crise extrême, ce qui incite à diversifier les assureurs et à ne pas surpondérer ce support ([[hyperinflation-et-extremes]]). Sa place juste est nette : le fonds euros remplace avantageusement le monétaire et la duration courte, jusqu'à la moitié de la poche obligataire environ. Il ne remplace ni la duration longue d'assurance-déflation ni les linkers.

## Le cahier des charges, en une grille

Voici la promesse du début, écrite. Une ligne par brique, avec le service qu'elle rend, l'horizon auquel elle le rend, le régime qui la met en défaut et la place qu'elle occupe. Les parts se comptent sur la poche obligataire seule, l'or et les autres défenses relevant de la table des rôles ([[actifs-defensifs]]).

| Brique | Service | Duration | Ce qui la casse | Part |
|---|---|---|---|---|
| Fonds euros, monétaire | 2, les retraits du creux | 0 à 0,2 (effective 0) | Le retard sur les taux qui montent | Jusqu'à 50 % |
| État euro intermédiaire | 3, et 1 en désinflation | 5 à 8 | Le choc d'inflation | Le solde |
| État euro long | 1, l'assurance-déflation | 15 à 20 | Le choc d'inflation, amplifié | 10 à 20 % |
| Linkers euro courts | L'inflation par surprise | 3 à 5 | Les taux réels qui montent | 25 à 50 % |
| Crédit investment grade | 3, et du rendement en plus | Celle du cœur | La récession sévère | Dose modérée |
| High yield, émergent, CoCos | Aucun | Sans objet | Toute récession | 0 % |

La colonne duration est celle qui rend la grille exécutable. Elle relie chaque brique à l'horizon de son usage, et c'est cette cohérence, et non une vue de taux, qui décide de ce que vous achetez.

::: exemple Une poche obligataire écrite
Le plan : 1,6 M€, 65 % actions, 35 % défensif, phase à découvert de 14 ans. La poche défensive remplit la grille, service par service, en points de portefeuille. Buffer et retraits proches, 8 % en fonds euros (service 2, zéro vol). Cœur amortisseur, 12 % en obligations d'État euro 5-8 ans (service 3, et service 1 en régime désinflationniste). Assurance-déflation, 4 % en État euro 15 ans et plus (service 1 version puissante, dose assumée). Ligne inflation, 8 % en linkers euro courts plus 3 % d'or ([[obligations-indexees]], [[or-en-retrait]]). La vérification en simulation, contre la même allocation en « 35 % aggregate », donne un scénario central équivalent, une ruine plus basse de 1,2 point sous le stress de séquence, et le millésime 1973 qui traverse (le broad-sample, qui garde son propre 60/40, ne peut pas mesurer ce changement). La poche a un cahier des charges, et chaque ligne un métier. C'est tout ce que « les obligations » veulent dire.
:::

## L'essentiel à retenir

- Deux idées suffisent : prix ≈ −duration × Δtaux, et YTM d'aujourd'hui = espérance à l'horizon de la duration. L'obligation est le seul actif à l'espérance affichée. « Tenir à échéance » verrouille le rendement nominal promis sans effacer le coût d'opportunité d'une hausse des taux. Un fonds roulant à duration constante reste en outre exposé aux chocs ultérieurs si sa duration dépasse la moitié de votre horizon.
- Trois services (amortir, financer les retraits au creux, borner la volatilité), tous conditionnels au régime. La corrélation actions-obligations suit le régime d'inflation (négative de 2000 à 2021, positive avant et depuis 2022). Ne recopiez pas les backtests de l'âge d'or.
- Quatre décisions, que la grille de la poche résume ligne à ligne : la qualité (État ou investment grade, jamais de high yield), la duration par service, la part indexée et la devise. Cette dernière ne se négocie pas. La poche obligataire se tient en euros ou couverte en euros, et l'exposition au change se prend côté actions.
- Le fonds euros remplace le monétaire et la duration courte (garantie, lissage, fiscalité), pas la convexité de crise ni les linkers. Jusqu'à la moitié de la poche, pas au-delà.
- 2022 est la leçon à encadrer. Une poche défensive mono-régime coûte quinze points l'année où son régime casse. La défense se diversifie ([[actifs-defensifs]]), et un simulateur la met à l'épreuve sur les millésimes inflationnistes.

---

## Pour aller plus loin

- Ilmanen, *Expected Returns*, chapitres taux et prime de terme : la référence sur ce que les obligations paient vraiment.
- La recherche sur la corrélation actions-obligations et le régime d'inflation (AQR, « A Changing Stock-Bond Correlation », et les travaux de la BRI) : le paramètre central documenté.
- Early Retirement Now, volet 21 (obligations et crédit immobilier) et les analyses d'allocation ([[serie-ern]]).
- Dans ce livre : [[obligations-indexees]] et [[echelle-obligataire]] (les deux compléments directs), [[actifs-defensifs]] (la table des rôles), [[allocation-actions-obligations]] (le ratio).
