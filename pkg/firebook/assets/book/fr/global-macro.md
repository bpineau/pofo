# Global macro et primes alternatives : la diversification des grandes maisons

Après le suivi de tendance ([[managed-futures]]) et l'achat de volatilité ([[long-volatility]]), il reste un continent à explorer dans les stratégies alternatives : le **global macro**. Ces fonds parient sur les grandes forces économiques, taux d'intérêt, devises, inflation, matières premières, indices actions, plutôt que sur des titres individuels. C'est la famille des légendes. Celle de Soros contre la livre sterling en 1992, celle de Druckenmiller. Mais c'est aussi une industrie moderne, largement systématique, qui a traversé 2000-2002, 2008 et 2022 en territoire positif pendant que les portefeuilles classiques souffraient.

Cet article explique ce que ces stratégies font vraiment. D'où viennent leurs rendements, avec la notion de **primes alternatives** et le commodity carry en étude de cas. Ce que les indices de hedge funds montrent honnêtement. Et pourquoi la conclusion pratique du rentier européen reste plus modeste que la promesse. Après lecture, vous saurez trier une plaquette de fonds « alternatif » en dix minutes, et éviter les produits qui ont ruiné la catégorie dans les années 2010.

::: cle L'idée en une phrase
Le global macro cherche du rendement dans les **déséquilibres macroéconomiques** plutôt que dans la croissance des entreprises : une banque centrale en retard sur l'inflation, une devise défendue à un niveau intenable, une courbe de taux distordue. Quand il fonctionne, il gagne précisément dans les régimes qui maltraitent les actions et les obligations ([[regimes-de-marche]]). Reste une question. Pouvez-vous, vous, acheter « quand il fonctionne » ? Car ici, contrairement au trend, il n'existe pas d'indice réplicable à bas coût.
:::

## Ce que fait un fonds macro, concrètement

La panoplie est large, mais les gestes de base se comptent sur une main.

Le **directionnel taux** anticipe le cycle des banques centrales : long des obligations avant les baisses de taux, short avant les hausses. Les fonds macro ont joué 2022 dans ce sens, en position short duration (vendeurs d'obligations, gagnants quand les taux montent), pendant que le 60/40 vivait sa pire année.

Les **devises** jouent les écarts de politique monétaire et les régimes de change. C'est historiquement le terrain des coups célèbres.

Le **relative value** (arbitrage de valeur relative) parie sur un écart entre deux instruments liés, deux maturités d'une même courbe ou deux pays voisins, plutôt que sur une direction.

Les **matières premières** suivent les cycles d'offre, la géopolitique et la saisonnalité.

Reste la manière. La version discrétionnaire confie ces jugements à une équipe. La version systématique les encode en règles, et le trend n'en est qu'un sous-ensemble, industrialisé et transparent.

Vu à travers les indices de la catégorie (HFRI Macro, SG Macro Trading Index), le profil a trois traits utiles au rentier. D'abord une corrélation aux actions durablement faible, de 0 à 0,3 selon les périodes. Ensuite des performances positives dans les trois grands régimes hostiles récents, 2000-2002, 2008 et 2022. Enfin une espérance de long terme réelle mais modeste après frais. Cette espérance s'est nettement érodée depuis 2010 : la décennie de taux zéro et de marchés administrés a privé la stratégie de son carburant, les cycles divergents. Les années 2021-2023 l'ont ravivée.

::: science Ce que les indices montrent, et ce qu'ils cachent
Trois précautions de lecture, par ordre d'importance.

La dispersion d'abord. L'écart entre le premier et le dernier quartile des fonds macro dépasse 10 points par an, bien plus que pour le trend. « Acheter la catégorie » via un indice n'est pas possible, car les indices de hedge funds ne sont pas investissables. Et acheter un fonds unique vous expose surtout au talent, bon ou mauvais, de ce seul fonds.

Les biais ensuite. Les bases de données de hedge funds surestiment la performance passée de 2 à 4 points par an, sous l'effet du biais du survivant et de la déclaration volontaire ([[pieges-des-simulateurs]] en détaille la mécanique).

La convergence enfin. La part investissable et réplicable du macro, les primes systématiques et le trend en tête, est déjà accessible ailleurs à frais réduits. Ce qui reste en propre au macro discrétionnaire, l'alpha de jugement, est réel chez les meilleurs mais indétectable à l'avance. La recherche sur la persistance des gérants est sans appel : la performance passée ne prédit à peu près rien ([[facteurs-fama-french]] fait le même constat côté fonds actions).
:::

## Les primes alternatives : le catalogue derrière le rideau

Dans les années 2010, l'industrie a proposé de démonter les hedge funds en pièces détachées : les **primes de risque alternatives** (alternative risk premia, ARP). Ce sont des stratégies systématiques long-short, censées capturer chacune une source de rendement documentée ([[primes-de-risque]] revient sur la notion de prime).

Le catalogue standard tient en quelques lignes. Le momentum et le trend, qui suivent les mouvements. Le **carry** (portage), qui achète les actifs offrant un revenu implicite élevé à prix inchangé (écart de taux entre devises, coupons obligataires, pente favorable de contrats à terme) et les finance en vendant ceux dont le portage est faible ou négatif. La **value**, qui achète le décoté et vend le cher. Et quelques primes plus techniques, comme la vente de volatilité, soit [[long-volatility]] vue de l'autre côté du comptoir.

**Étude de cas : le commodity carry.** Une matière première ne se détient pas comme une action. On détient des contrats à terme qu'il faut renouveler à échéance, ce qu'on appelle rouler la position. Quand la courbe est en **backwardation** (déport), les échéances lointaines cotent moins cher que le prix spot (le prix au comptant, pour livraison immédiate) : à prix spot constant, le contrat remonte progressivement vers le spot au fil du temps et dégage un rendement positif, le roll yield. En **contango** (report), c'est l'inverse : à spot constant, le contrat acheté plus cher converge vers le bas au fil des jours et ronge lentement la performance. La perte ne tombe pas le jour du renouvellement, opération neutre en valeur, mais s'écoule en continu pendant toute la détention ; et si le prix spot chute davantage que la pente initiale, même une courbe en backwardation perd de l'argent.

Le carry systématique est donc long des matières premières en backwardation et short de celles en contango. Il capture ainsi un écart documenté sur un siècle. La littérature de référence, de Gorton-Rouwenhorst aux travaux d'AQR, mesure des primes brutes de 3 à 6 %/an pour les versions long-short.

C'est aussi la leçon cachée des ETF matières premières « simples ». Un tracker long-only sur un indice large passe le plus clair de son temps à payer le contango, ce qui explique des décennies de performance décevante malgré des prix spot en hausse. Si vous détenez des matières premières hors or, le véhicule à roll optimisé n'est pas un raffinement : il limite le coût du renouvellement des contrats, qui ronge souvent ces positions ([[or-en-retrait]] traite le cas à part de l'or).

::: figure carry-courbes
Le roll yield en une image, à prix spot constant. En backwardation, le contrat acheté sous le spot converge vers lui au fil du temps et rapporte si le spot ne recule pas. En contango, c'est l'inverse : un tracker naïf subit cette pente négative en continu au fil de la détention.
:::

**Le crash-test de la catégorie.** Les fonds ARP au format UCITS ont connu leur heure de gloire vers 2015-2017. Puis vint le désastre, commercial et boursier, en 2018-2020. La prime value a traversé son pire épisode historique. La vente de volatilité a explosé en février 2018, puis en mars 2020. Et les paniers « toutes primes » ont perdu 15 à 25 % là où le marketing promettait une décorrélation tranquille. Beaucoup ont fermé.

Une propriété structurelle explique cette fragilité : contrairement au suivi de tendance (au profil convexe, ou skew positif, fait de petites pertes fréquentes et de gros gains en crise), les primes de **carry** présentent un **skew négatif**. Elles encaissent des gains modestes et réguliers par temps calme, puis subissent des décrochages brutaux lors des krachs de liquidité, quand tout le monde dénoue les mêmes positions en même temps (en 2008, en mars 2020, ou encore lors du débouclage éclair du carry sur le yen en août 2024). Pour un rentier, cette asymétrie inverse place naturellement le trend au premier étage et relègue le carry au rang de complément secondaire.

Les leçons sont durables. Les primes alternatives sont réelles mais cycliques, et chacune a ses hivers de 5 à 10 ans, comme le trend. Leurs corrélations entre elles montent dans les crises de liquidité. Et les frais, 1 à 2 %/an, consomment une part majeure d'une espérance brute déjà modeste. Une prime de 4 % brut, moins 1,5 % de frais et 31,4 % de fiscalité, ne laisse pas grand-chose pour la patience qu'elle exige.

## Le verdict pratique du rentier européen

Il tient en une hiérarchie simple, à trois étages.

**Premier étage, largement suffisant.** La part investissable et prouvée du macro s'appelle le suivi de tendance. Elle a son article, ses véhicules UCITS contrôlables contre un indice public, et sa place de 5 à 15 % dans la table des défenses ([[managed-futures]], [[actifs-defensifs]]).

**Deuxième étage, optionnel.** Une matière première diversifiée à roll optimisé, ou un fonds multi-primes survivant de la purge de 2020. Trois conditions alors : un historique réel d'au moins dix ans, des frais fixes sous 1,5 % sans commission de performance, et une corrélation aux actions vérifiée sous 0,3 sur l'ensemble de l'historique (un seul exercice annuel est trop bruité pour juger une corrélation), accompagnée d'un comportement maîtrisé lors de chocs de natures opposées comme mars 2020 et 2022, ainsi que 2008 lorsqu'un historique réel remonte jusque-là. Le test est exigeant à dessein.

**Troisième étage, fermé.** Les grands fonds macro discrétionnaires qui font les livres d'histoire ne sont pas accessibles au particulier européen. Leurs clones grand public n'ont ni leurs équipes ni leurs résultats.

La grille de lecture d'une plaquette « alternative » tient en cinq questions.

1. Que fait le fonds quand les actions montent trois ans de suite ? S'il gagne aussi, vérifiez que ce n'est pas du beta déguisé : gagner en même temps ne prouve rien, mais suivre les actions de près, si.
2. Quel est son pire drawdown, et en quelle année ? S'il coïncide avec celui des actions, la diversification risque d'être décorative.
3. Quels sont les frais totaux, commission de performance incluse ?
4. Contre quel indice public se compare-t-il ? Pas de référence, pas d'achat.
5. Et la question qui tue : pourquoi cette stratégie rapporte-t-elle, qui paie, et pourquoi continuera-t-il de payer ([[primes-de-risque]]) ?

Un vendeur qui répond « notre modèle propriétaire » à la cinquième question vous a déjà répondu.

::: exemple Une poche alternative complète, dimensionnée
Plan de 1,2 M€, retrait 45 000 €/an, horizon de 40 ans. Budget alternatif total plafonné à 20 %. Au-delà, l'écart psychologique avec un portefeuille classique devient ingérable ([[psychologie-du-retrait]]).

L'allocation retenue : 10 % de trend UCITS contrôlé contre le SG Trend, 5 % d'or, et 5 % laissés au choix. Pour ces derniers 5 %, deux options. Soit un second programme trend d'une autre maison, pour diversifier le gérant, ce qui est le choix le plus sobre. Soit un multi-primes survivant qui coche les cinq questions.

Avant d'acheter cette troisième poche, un simulateur doit montrer une chose, un gain d'au moins 0,1 point de SWR sur le stress 1966/1973 par rapport à la version sans elle. Précision importante : aucun fonds multi-primes lancé autour de 2015-2020 n'ayant d'historique réel sur 1966-1973, ce test passe nécessairement par un proxy ou un backcast fragile ([[managed-futures]]), ce qui renforce l'exigence d'une marge nette avant d'ajouter de la complexité. Sinon, la complexité ajoutée ne justifie pas sa place. Verdict fréquent : la troisième poche n'apporte presque rien une fois le trend et l'or en place, et la version simple gagne par forfait.
:::

## L'essentiel à retenir

- Le global macro parie sur les déséquilibres macro (taux, devises, matières premières). Il a historiquement gagné dans les régimes hostiles aux portefeuilles classiques, en 2000-2002, 2008 et 2022, avec une corrélation aux actions durablement faible.
- Mais la catégorie n'est pas indexable : dispersion énorme entre gérants, biais du survivant dans les bases (2 à 4 points/an), aucune persistance détectable, et grands fonds fermés au particulier.
- Les primes alternatives (trend, carry, value long-short) sont documentées, mais cycliques et chères. Surtout, les primes de carry portent un **skew négatif** qui décroche dans les chocs de liquidité (2008, mars 2020, août 2024 sur le yen), à l'opposé du trend ; la purge 2018-2020 des fonds ARP UCITS (−15 à −25 %) a montré ce que valent les paniers vendus sur la décorrélation.
- Le commodity carry explique un fait pratique majeur : un ETF matières premières long-only paie le contango la plupart du temps, seul un véhicule à roll optimisé (ou long-short) tient la route.
- Hiérarchie du rentier : le trend d'abord (la part investissable du macro), une éventuelle poche complémentaire soumise aux cinq questions et au test du simulateur, et l'essentiel du budget ailleurs. La diversification qui compte se joue en 10-20 % de poche alternative totale, pas en collection de fonds.

---

## Pour aller plus loin

- Gorton & Rouwenhorst, « Facts and Fantasies about Commodity Futures » (2006) et sa mise à jour 2015 : la base du dossier matières premières.
- AQR, « Carry » (Koijen, Moskowitz, Pedersen, Vrugt, 2018) : la prime de carry mesurée sur toutes les classes d'actifs.
- Antti Ilmanen, Expected Returns (2011) : le manuel de référence des primes, alternatives comprises ([[rendements-attendus]]).
- HFR et Société Générale (SG Macro Trading Index) : les indices publics pour situer n'importe quel fonds macro.
- Dans ce livre : [[managed-futures]] (la part investissable), [[long-volatility]] (la prime de variance, vue acheteur), [[primes-de-risque]] (pourquoi une prime existe et persiste), [[actifs-defensifs]] (la table des rôles).
