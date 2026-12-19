# La série Safe Withdrawal Rate d'ERN : guide de lecture

S'il ne fallait recommander qu'une seule source externe sur tout le sujet de ce livre, ce serait celle-là : la « Safe Withdrawal Rate Series » du blog *Early Retirement Now* (ERN). Elle est tenue par Karsten Jeske, docteur en économie passé par la Fed d'Atlanta et la gestion quantitative, retraité précoce en 2018. Plus de soixante volets depuis 2016, tous fondés sur des simulations reproductibles à partir de données mensuelles américaines depuis 1871. Article après article, ils ont démonté les slogans du FIRE de première génération et posé l'essentiel de ce qui se dit de sérieux sur les retraites longues.

Cette page est un guide de lecture : les résultats majeurs de la série, où les trouver, et ce qu'il faut savoir de ses partis pris pour la lire intelligemment. Beaucoup d'articles de ce livre dialoguent avec elle ; celui-ci vous donne la carte.

::: cle Pourquoi cette série compte
Avant ERN, le débat FIRE opposait des slogans (« 4 %, c'est réglé » contre « tout peut arriver »). La série a imposé une méthode. Des simulations exhaustives sur 150 ans de données mensuelles, tous les millésimes, des horizons de 50-60 ans. Et une honnêteté systématique sur ce qui marche, ce qui ne marche pas, et combien ça coûte. On peut être en désaccord avec ses conclusions (certains le sont, [[anarkulova-cederburg]]) ; on ne peut plus revenir aux slogans.
:::

## L'auteur et la méthode

Le cadre de travail d'ERN est constant sur toute la série. Données mensuelles américaines depuis 1871 (actions S&P composite, obligations d'État à 10 ans, via Shiller). Des retraites simulées à tous les mois de départ possibles, sur des horizons de 30 à 60 ans. Et un critère regardé de près, qui n'est pas seulement la ruine, mais aussi la richesse finale et le chemin, c'est-à-dire à quel moment l'échec survient et ce qu'on a vécu d'ici là. Les outils sont publics. La « toolbox » Google Sheets du volet 28 permet de refaire chaque calcul chez soi.

Deux partis pris sont à connaître pour la lire correctement. Le premier tient aux données, qui sont américaines. La série hérite donc du biais optimiste de l'échantillon ([[etude-trinity]], [[anarkulova-cederburg]]). ERN le sait, le dit, et considère que 150 ans de données mensuelles d'un grand marché, 1929 et 1966 compris, disciplinent déjà fortement les conclusions. Le second tient à une posture. ERN écrit pour le retraité précoce qui ne veut pas dépendre de la chance. De là vient une exigence de robustesse, souvent « survivre au pire millésime », plus dure que les 90-95 % de succès des praticiens ([[guardrails-morningstar]], [[ruine-et-probabilites]]).

## Les résultats majeurs, partie par partie

Voici d'abord la carte synthétique des grands blocs de la série, suivie de l'essentiel de chaque bloc.

| Thème | Volets clés | Conclusion majeure | Article associé |
|---|---|---|---|
| Socle et horizons longs | 1-3, 26 | 3,25-3,5 % rigide sur 50-60 ans ; le CAPE au départ déplace fortement le taux | [[la-regle-des-4-pourcents]], [[valorisations-et-cape]] |
| Risque de séquence | 14-15, 38, 53 | Les 5-10 premières années dominent ; le risque se recalcule en cours de route | [[sequence-des-rendements]] |
| Flexibilité et guardrails | 9-11, 23-25, 58 | La flexibilité réaliste ne vaut que 0,3-0,5 pt ; Guyton-Klinger cache des coupes durables | [[guyton-klinger]], [[flexibilite-realite]] |
| Règles CAPE | 18, 54 | Taux indexé sur 1/CAPE : contracyclique et auto-lissant | [[regles-cape]] |
| Cash et buckets | 12, 48, 55 | Le buffer seul améliore peu la ruine mathématique ; les buckets sont souvent du timing | [[cash-buffer]], [[strategie-buckets]] |
| Glidepaths | 19-20, 43 | Partir à ~60 % actions et remonter gagne +0,1 à +0,3 pt sur les pires millésimes | [[glidepaths]] |
| Inflation | 41, 51 | L'inflation des 10 premières années coûte ~0,2 pt de SWR par point d'inflation | [[inflation-et-taux-de-retrait]] |
| Actifs et rentes | 29-36, 40, 49, 52, 56, 59 | Illusions des dividendes, rôle partiel de l'or, rentes, immobilier, levier mesuré | [[or-en-retrait]], [[rentes-et-annuites]] |
| Recettes « taux haut » | 62-65 | Critique du SCV, du risk parity et du 4,7 % de Bengen ; momentum tactique en appoint | [[facteurs-fama-french]], [[portefeuilles-tous-temps]] |
| Vie pratique et psychologie | 21-22, 27, 37, 42, 47, 60 | Crédit en retraite, OMY chiffré, marchés baissiers, critique de *Die With Zero* | [[une-annee-de-plus]], [[depenses-en-retraite]] |

**Le socle : 4 % n'est pas fait pour vous (volets 1-3, 26).** C'est le résultat fondateur de la série. La règle des 4 % tient sur 30 ans. Mais un horizon de 50-60 ans exige plutôt 3,25-3,5 % en rigide (c'est-à-dire sans aucune flexibilité sur le montant des retraits), et le taux sûr dépend fortement des valorisations de départ (volet 3). À CAPE élevé, au-dessus de 20, les SAFEMAX historiques tombent, tous horizons confondus. Le volet 26 (« Ten Things the Makers of the 4% Rule Don't Want You to Know ») est le meilleur résumé grand public ([[la-regle-des-4-pourcents]], [[valorisations-et-cape]]).

**La séquence explique tout (volets 14-15).** La série y démontre, chiffres à l'appui, que le rendement moyen sur 30 ans compte moins que le rendement des 5-10 premières années. C'est le cœur de [[sequence-des-rendements]]. Corollaire du volet 53, l'épargnant et le rentier ont des expositions opposées à la séquence. Et le volet 38 répond à la question qui suit naturellement, peut-on cesser de s'inquiéter après une bonne première décennie ? Pas tout à fait : le risque se recalcule à chaque revue, à partir du capital qui reste.

**La flexibilité est surestimée (volets 9-11, 23-25, 58).** C'est le bloc le plus dérangeant de la série, et le plus utile. Les règles de Guyton-Klinger (volets 9-10) affichent des taux de « succès » flatteurs. Mais dans les mauvais millésimes, ces taux se paient par des décennies de dépenses amputées de 30-45 %. La ruine est simplement remplacée par une pauvreté prolongée qu'aucun tableau de taux de succès ne montre ([[guyton-klinger]]). Les volets 23-25 et 58 généralisent le constat. Toute flexibilité réaliste, bornée et tenable, vaut quelques dixièmes de point de taux de retrait, pas la magie annoncée ([[flexibilite-realite]]). C'est ce résultat qui a poussé tout le domaine à afficher le niveau de vie vécu, pas seulement la survie du portefeuille ([[utiliser-la-page-fire]]).

**Le CAPE comme règle, pas comme peur (volets 18, 54).** C'est la proposition constructive de la série. Des règles de retrait fondées sur le CAPE, où le taux, initial comme courant, s'ajuste aux valorisations, formalisées au volet 54. Le simulateur FIRE de pofo s'en inspire, mais pour un autre usage : son ancre CAPE ne règle pas les retraits, elle fixe l'hypothèse de rendement, un choix de modélisation qui se justifie à part ([[regles-cape]], [[valorisations-et-cape]]).

**Les buckets et le cash ne font pas ce qu'on croit (volets 12, 48, 55).** C'est une analyse à contre-courant du dogme des buckets. Un matelas de cash consommé puis rechargé mécaniquement réduit peu le risque de ruine, car le cash coûte en rendement ce qu'il économise en séquence. Et les stratégies de buckets populaires sont souvent du market timing déguisé, sans règle claire ([[cash-buffer]], [[strategie-buckets]], [[recharger-ou-pas]]). La nuance est importante. La simulation aboutit au même ordre de grandeur, l'arbitrage du buffer y étant généralement plat ([[cash-buffer]]). Cela n'enlève rien à la valeur psychologique et de gouvernance du buffer ([[psychologie-du-retrait]]).

**Les glidepaths marchent (volets 19-20, 43).** C'est la contrepartie positive. Partir avec 60 % d'actions et remonter vers 100 % en une dizaine d'années gagne 0,1 à 0,3 point de taux de retrait sur les pires millésimes, pour un coût modeste dans les bons. La protection se concentre sur la fenêtre fragile ([[glidepaths]], [[les-trois-phases]]).

**L'inflation, par les deux bouts (volets 41, 51).** Le volet 41 demande si une inflation basse au départ autorise un taux plus haut ; le volet 51 répond que le niveau du jour du départ ne prédit presque rien, car c'est l'inflation des années **suivantes** qui rabote le taux soutenable, environ 0,2 point par point d'inflation moyenne des dix premières années ([[inflation-et-taux-de-retrait]]).

**Rentes, obligations, or, immobilier, levier (volets 29-31, 34-36, 40, 49, 52, 56, 59).** Ce sont les inventaires d'actifs. L'illusion du rendement (yield illusion) des portefeuilles à dividendes, puisque vivre de ses dividendes n'est pas plus sûr (volets 29-31 et 40, [[erreurs-classiques-fire]]). L'or comme couverture partielle de séquence (volet 34, [[or-en-retrait]]). L'immobilier (volet 36, [[immobilier-en-retrait]]). Les rentes et la Sécurité sociale américaine, à adapter au système français (volets 56, 59, [[rentes-et-annuites]], [[retraite-legale]]). Le levier, sophistiqué et à petites doses (volets 49, 52, [[levier-et-marges]]).

**Les promesses de taux plus élevés, une par une (volets 62-65).** Les derniers volets passent au banc d'essai quatre recettes censées relever le taux sûr. Le small-cap value d'abord, conclusion négative (volet 62, 2025, [[facteurs-fama-french]]). L'allocation tactique par le momentum ensuite, la seule qui convainc Jeske, et c'est une règle de son cru. Un mélange 50 % actions et 50 % de cette stratégie porte le taux sûr du pire millésime américain à 4,24 % sur 30 ans, contre 3,84 % pour un 75/25 (données mensuelles Shiller depuis 1871, obligations à 10 ans, retraits mensuels et frais inclus, d'où l'écart avec les 4,0-4,15 % annuels cités plus haut), mais il déconseille la plupart des ETF de managed futures (volet 63, 2025, [[managed-futures]]). Puis les portefeuilles en risk parity, All-Weather et Golden Butterfly en tête, qu'il juge inférieurs à un simple 75/25 (volet 64, 2026, [[portefeuilles-tous-temps]]). Enfin le nouveau portefeuille à cinq styles de Bengen et ses 4,7 %, dont le gain tiendrait à la prime des petites capitalisations d'avant 1981 (volet 65, 2026, [[facteurs-fama-french]]). Jeske en tire une leçon commune : une brique qui vous convainc s'ajoute à un portefeuille riche en actions, elle ne justifie pas une recette qui les dilue. Ces quatre volets se lisent avec le dernier filtre décrit plus bas.

**Les à-côtés qui changent la vie (volets 21-22, 27, 37, 42, 47, 60).** Le crédit immobilier en retraite, où garder son emprunt revient à parier avec du levier sur la séquence (volet 21). Le « one more year » chiffré (volet 42, [[une-annee-de-plus]]). Ce qui mérite un calcul fin et ce qu'on peut approcher au jugé, du rythme des retraits à la dérive des dépenses (volet 47, [[quand-s-inquieter]]). Traverser un marché baissier (volet 37, [[marche-baissier-en-retraite]]). Et la critique de « Die With Zero » (volet 60, [[depenses-en-retraite]]).

::: astuce Par où commencer, selon votre question
Le tour d'horizon → volets 1 et 26. « Combien puis-je retirer ? » → volets 2-3 puis 54 (CAPE). « La flexibilité me sauvera-t-elle ? » → volets 23-25 puis 58. « Mon allocation autour du départ » → volets 19-20. « Les buckets ? » → volets 12 et 48. Chaque volet se lit en 20-40 minutes. La série entière est de fait un livre, plus long que celui-ci, et elle le complète. ERN pousse les simulations américaines plus loin, tandis que ce livre couvre le cadre français, l'échantillon mondial et l'outillage du simulateur.
:::

## Lire ERN avec les bons filtres

Quatre filtres pour la lire depuis la France.

**Le filtre géographique.** Tout est américain : les données, la fiscalité, la Social Security, les comptes 401(k). Les mécanismes se transposent parfaitement, qu'il s'agisse de la séquence, du CAPE, des glidepaths ou de la flexibilité. Les chiffres, eux, héritent du biais d'échantillon et restent plutôt optimistes ([[anarkulova-cederburg]]). Quant au chapitre fiscal, il ne se transpose pas du tout ([[enveloppes-francaises]], [[taxe-puma]]).

**Le filtre de posture.** L'exigence « survivre au pire millésime historique » est une posture de prudence assumée, plus dure que les 90-95 % de succès des praticiens. Si vous avez des filets solides (pension, employabilité, flexibilité réelle), les recommandations d'ERN sont pour vous une borne prudente, pas un minimum vital ([[ruine-et-probabilites]], [[combien-il-vous-faut]]).

**Le filtre du perfectionnisme.** La série démontre qu'on peut raffiner sans fin, jusqu'au dixième de point de SWR ou à l'allocation à 5 % près. Gardez un rappel utile en tête à la lecture. Les trois premiers leviers d'un plan réel restent les dépenses auditées, la pension comptée et une règle écrite ([[erreurs-classiques-fire]]). Le raffinement vient après.

**Le filtre de l'hypothèse et de la taille d'échantillon.** Les volets récents tranchent plus sec que les premiers, sur un ton volontiers polémique. Leurs conclusions reposent pourtant sur un échantillon unique de 155 ans d'histoire américaine, soit à peine 2,5 fenêtres de 60 ans réellement indépendantes (le reste se chevauche massivement), et sur des choix qui se discutent. Les fonds récents y sont reconstitués par un modèle à facteurs, ajusté sur une vingtaine d'années d'ETF. Les primes futures des facteurs (taille, value) y sont souvent ramenées à zéro, ce qui est une hypothèse et non un constat, même si l'auteur teste aussi des variantes plus généreuses. La règle de momentum du volet 63 est celle de l'auteur, jugée sur l'histoire qui a servi à la concevoir. Et l'or y est rejoué avant 1971, quand son prix était administré. Ce sont des contre-expertises sérieuses, à lire comme telles, pas des verdicts.

::: terrain Ce que la communauté en a fait
La série a durablement changé la conversation FIRE. « Quel est ton SWR ? » a remplacé « Tu as fait tes 25x ? ». Les simulateurs sérieux affichent désormais le niveau de vie vécu, et pas seulement le taux de succès. Et « ERN Part N » est devenu une référence courante sur les forums, signe d'une communauté qui a monté son niveau d'exigence. Un conseil d'expérience pour finir. Ne lisez pas les 60 volets d'affilée. Prenez ceux qui répondent à votre question du moment, puis revenez-y. C'est une encyclopédie, pas un roman.
:::

## L'essentiel à retenir

- La série SWR d'ERN ([earlyretirementnow.com](https://earlyretirementnow.com), plus de 60 volets depuis 2016) est la référence moderne du retrait de long horizon : méthodique, reproductible, gratuite.
- Ses résultats structurants : 3,25-3,5 % rigide pour 50-60 ans, le rôle dominant de la séquence et des valorisations, la flexibilité surestimée (elle déplace la douleur), les buckets démystifiés, les glidepaths validés.
- Ses partis pris : données américaines (chiffres plutôt optimistes), exigence de pire cas (recommandations plutôt prudentes). Les deux biais jouent en sens contraires, mais le biais américain l'emporte encore largement : le SAFEMAX américain (3,8-4,1 % sur 30 ans) reste bien au-dessus du taux à 5 % d'échec sur l'échantillon mondial (2,3-2,7 %).
- Depuis la France : gardez les mécanismes, adaptez les chiffres, ignorez le chapitre fiscal américain. Ce livre fait la jonction.
- Beaucoup de concepts du simulateur FIRE de pofo (ancre CAPE, niveau de vie vécu, stress de séquence, arbitrage buffer) sont en dialogue direct avec cette série ([[utiliser-la-page-fire]], [[la-machine-pofo]]).

---

## Pour aller plus loin

- Le point d'entrée : [earlyretirementnow.com/safe-withdrawal-rate-series/](https://earlyretirementnow.com/safe-withdrawal-rate-series/) (la table des matières complète et tenue à jour de la série).
- La toolbox (volet 28) : le classeur de simulation public, pour refaire les calculs.
- Karsten Jeske en podcast (ChooseFI, Rational Reminder, Bogleheads) : la version orale, souvent plus accessible, des mêmes résultats.
- Les contrepoints dans ce livre : [[anarkulova-cederburg]] (l'échantillon au-delà des États-Unis) et [[guardrails-morningstar]] (la lecture praticienne, moins pire-cas).
