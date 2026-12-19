# Utiliser le simulateur FIRE de pofo

Le simulateur FIRE de pofo est un laboratoire de plan de retraite, qui s'ouvre dans un navigateur. L'interface est en anglais (les libellés exacts figurent ici entre guillemets) et cet article de référence est conçu pour rester ouvert à côté de l'écran. Vous y décrivez votre situation : capital, dépenses, âge, pension, règles de dépense. Il déroule alors ce plan sous six modèles de marché : les uns rejouent vos fonds, d'autres les calibrent avec prudence, les deux derniers le soumettent à des crash-tests plus durs que votre portefeuille. Cette page explique dans quel ordre lire les sections, ce que contrôle chaque groupe de paramètres et surtout comment **interpréter** ce que vous voyez. L'outil est conçu pour instruire une décision, pas pour rendre un verdict.

::: cle La philosophie de l'outil
Un seul chiffre de ruine est une opinion de modèle ([[ruine-et-probabilites]]). Le simulateur affiche donc votre plan sous six lentilles à la fois, réparties en deux groupes. Les quatre premières colonnes portent sur **votre portefeuille** (historique rejoué, bootstrap, Student-t central et stress de séquence). Les deux dernières (broad-sample et décennie perdue) sont des **crash-tests** qui répondent à « et si ? », pas des estimations de votre risque. La bonne décision est celle qui reste confortable dans les colonnes de votre portefeuille et qui passe les crash-tests à un prix que vous acceptez.

Les deux colonnes historiques supposent que vous avez chargé votre portefeuille. Sans lui, elles disparaissent tout simplement, et le simulateur le signale sous la jauge par la pastille « History: Parametric ». Il reste alors les modèles paramétriques et le siècle des 16 pays, qui ne dépend d'aucun portefeuille.
:::

## Démarrer : sans portefeuille, ou avec le vôtre

**Sans portefeuille**, le simulateur s'ouvre en mode paramétrique : le marché n'est décrit que par trois curseurs (rendement réel μ, volatilité σ, épaisseur des queues df). C'est le mode « bac à sable », parfait pour comprendre les mécanismes et dimensionner grossièrement. Il démarre sur un cas d'école qui ne vous décrit pas : 600 000 € de capital, 24 000 € de dépenses nettes annuelles, départ à 40 ans, horizon de 42 ans, une pension de 12 000 € à partir de l'année 25, un matelas de trois ans, et un marché à μ 5 %, σ 11 %, df 5. Ce sont des repères de démonstration, à remplacer par vos chiffres avant toute lecture sérieuse.

**Avec votre portefeuille**, l'outil reconstruit l'historique réel long de **vos** lignes (via les extensions `SIM`), le déflate en euros constants, et en tire deux choses. D'abord les paramètres du modèle central : μ, σ et df ajustés sur vos fonds, puis mélangés vers le prior broad-sample (des actions mondiales génériques ; voir plus bas). Ensuite deux modèles purement historiques, les fenêtres historiques et le bootstrap par blocs ([[historique-vs-parametrique]]). Vous pouvez aussi faire glisser le poids de chaque ligne et voir la ruine se recalculer en direct. C'est le mode qui vaut le détour : les deux colonnes de données n'existent qu'à ce prix.

En version web, un portefeuille se transmet dans l'adresse : `/firesimulator/e/<exemple>/` charge l'un des portefeuilles d'exemple, `/firesimulator/p/<composition>/` une composition écrite à la main, dans la même grammaire que la page de comparaison. L'adresse complète de la page encode d'ailleurs l'ensemble de votre scénario (tous les curseurs, règles et flux datés), ce qui permet de le mettre en favori ou de le partager d'un lien. En bas du panneau de paramètres, le bouton « Save as my defaults » mémorise en outre vos valeurs personnelles de départ (capital, âge, horizon, dépenses, pension et rente) dans un cookie local sur ce navigateur. En ligne de commande, `pofo -fire` ouvre le simulateur nu et `pofo -fire portefeuille.txt` l'ouvre avec ce portefeuille chargé.

Tous les montants sont **réels** (pouvoir d'achat constant, l'inflation étant déjà retirée : un euro de l'année 30 vaut un euro d'aujourd'hui) et **nets d'impôt** (la fiscalité est modélisée à part, dans le groupe Taxes). Seule exception, le capital : saisissez-le à sa valeur de marché, plus-values latentes comprises, puisque la page calcule elle-même l'impôt sur ces gains. 60 000 €/an, c'est 5 000 €/mois de dépenses d'aujourd'hui, pour toujours ([[inflation-et-taux-de-retrait]], [[suivre-inflation]]).

## Le tableau de bord : la bande des modèles

Dès que vous faites défiler, la bande de plan collée en haut de page résume chaque modèle par une pastille colorée (vert = sûr, rouge = catastrophique à votre niveau de dépenses). Le tableau principal aligne les six colonnes, regroupées entre « your portfolio » et « stress tests · not forecasts ». **Ce tableau est un sélecteur.** Cliquez une colonne et **toutes** les sections de détail de la page se recalculent sous cette lentille (le soulignement ambre marque la colonne active).

| Modèle | Moyenne (μ) | Volatilité et queues (σ, df) | Séquence des années | Usage |
|---|---|---|---|---|
| **Historical windows** (fenêtres historiques) | Rendements mensuels réels de **vos** fonds (curseurs ignorés) | Rendements observés de vos fonds | Fenêtres réelles consécutives | Borne optimiste (un seul passé vécu) |
| **Block bootstrap** (bootstrap par blocs) | Rendements mensuels réels de **vos** fonds (curseurs ignorés) | Rendements observés de vos fonds | Rééchantillonnage par blocs de votre historique | Borne optimiste réarrangée |
| **Student-t** (central) | Curseur μ (ajusté sur vos fonds puis mélangé vers le prior ; « Anchor to CAPE » ne remplace que μ) | Curseurs σ et df (ajustés puis mélangés vers le prior) | Tirages annuels indépendants | Cas de planification par défaut |
| **Sequence stress** (stress de séquence) | Même moyenne de long terme que Student-t, par construction | Mêmes paramètres, volatilité ×1,5 en marché baissier | Grappes baissières persistantes (Markov, ~19 % des années) | Mesure du risque de séquence ([[sequence-des-rendements]]) |
| **Broad-sample** (échantillon large) | Panel JST de 16 pays développés, 1870-2020, en **60/40 domestique** (portefeuille et curseurs ignorés) | Données empiriques nationales | Blocs tirés dans un même pays (1929, années 1970, Japon) | Crash-test historique mondial ([[anarkulova-cederburg]]) |
| **Lost decade** (décennie perdue) | Votre μ central, tiré vers le bas par le creux (non conservateur de moyenne) | Vos σ et df centraux, volatilité ×1,4 en phase baissière | Long marché baissier synthétique d'environ dix ans | Crash-test extrême (à rendre **surmontable**) |

La règle de décision suggérée : planifiez sur le central (Student-t) et vérifiez que le stress de séquence ne renverse pas votre décision. Passez ensuite le broad-sample et la décennie perdue comme des crash-tests, en décidant vous-même du prix que vous êtes prêt à payer pour les réussir.

À côté du tableau, la jauge affiche la ruine du modèle sélectionné, comparée à votre ruine acceptable (le champ « acceptable ruin », 5 % par défaut). Ce seuil alimente tous les solveurs de la page ([[ruine-et-probabilites]] pour bien le choisir).

## Les sections, dans l'ordre de lecture

**§00 Where we are in the cycle** : le CAPE de Shiller du jour, replacé dans un siècle d'histoire. Pas un signal de timing : un rappel que le point de départ conditionne la première décennie, celle qui décide ([[valorisations-et-cape]]).

**§01 Simulated futures** : les cônes de richesse (fan charts) sous les quatre lentilles côte à côte, avec des trajectoires d'exemple, les échouées en rouge. Comment lire un cône sans se tromper : [[lire-un-fan-chart]].

Chaque fine ligne d'un cône est un futur entier, et il s'ouvre. Pointez-la puis cliquez (sur un écran tactile, touchez-la) : ce futur apparaît année par année, rejoué depuis son propre tirage. Le tableau donne pour chaque année l'âge, le rendement réel du marché, la richesse d'ouverture, les flux ponctuels, les revenus perçus, ce que le portefeuille a versé et la part prise au matelas, les ventes et leur impôt, puis le matelas et la richesse de clôture. Les années vécues sous le niveau prévu sont en ambre, celles qui suivent la ruine en rouge, et une ligne de totaux ferme le compte. C'est le chemin le plus court vers le pourquoi d'un échec. Un percentile redevient une vie, que l'on peut vérifier ligne à ligne.

**§02 The retirements that actually happened** : votre plan rejoué aux pires dates de départ du siècle, USA 1929, 1966, 2000, Japon 1990. Des millésimes réels, pas des tirages ([[etude-trinity]]).

**§03 The decisive decade** : la ruine décomposée selon le rendement des dix premières années de chaque scénario. C'est le risque de séquence rendu visible sur **votre** plan ([[sequence-des-rendements]]).

**§04 The spending you actually live** : ce que vos règles de dépense produisent réellement (le niveau de vie vécu année par année, et qui le finance, portefeuille, pension ou buffer). Cette section est cruciale dès que vous activez une règle de retrait flexible. La ruine baisse, mais vous voyez ici le **prix** payé, en années de dépenses réduites ([[flexibilite-realite]]).

**§05 Alive, broke or gone** : la ruine croisée avec la mortalité d'un couple français. Être ruiné à 61 ans ou à 92 ans, ce n'est pas le même événement. Chaque futur tire ici sa propre date de décès, pour chacun des deux membres du couple, sur une loi ajustée aux tables de l'INSEE. Le risque compté devient donc celui qui compte vraiment, être en vie et sans argent ([[horizon-et-esperance-de-vie]]).

Le graphique range, à chaque âge, tous les foyers simulés en cinq états qui s'empilent jusqu'à 100 %. En bas, en rouge, les foyers ruinés encore en vie. En haut, en gris, les foyers disparus, les deux membres décédés. Entre les deux, les foyers vivants qui ont encore de l'argent, en trois tons d'ambre selon leur richesse réelle comparée au capital de départ : au plus ce capital, entre une et deux fois ce capital, plus du double. Plus le ton est vif, plus le foyer est riche. Les deux risques occupent ainsi les deux bords, et chacun se lit contre un axe. La comparaison à faire est celle de la bande rouge et de la bande grise, le risque contre lequel on planifie à côté de celui qu'on oublie. Le début de la pension et l'achat d'une rente y sont marqués, et les parts de la dernière année s'affichent au bord droit. C'est ici qu'on relativise (ou non) un chiffre de ruine brut.

**§06 What moves the risk** : la frontière des règles de retrait (chaque règle = un point ruine × variabilité du niveau de vie, [[panorama-strategies-retrait]]), puis les leviers classés par sensibilité. On voit ce qui bouge vraiment votre risque, et ce qui ne le bouge pas.

**§07 Buffer & recovery** : l'arbitrage du matelas de liquidités (ruine et richesse finale selon le nombre d'années de buffer, [[cash-buffer]]), et la distribution des « années sous l'eau ». Elle montre combien de temps durent les traversées du désert que le buffer doit couvrir.

**§08 Plan detail** et **§09 Reaching your target** : le détail chiffré du plan sous le modèle sélectionné, et le menu du solveur. Ce menu liste les mouvements équivalents (dépenses en moins, coupe temporaire en krach, matelas de liquidités) qui ramèneraient chacun votre ruine sous votre seuil. C'est la section « négociation avec soi-même ». Elle chiffre le prix de chaque marge ([[une-annee-de-plus]]).

## Le panneau de paramètres, groupe par groupe

Le bouton « parameters » ouvre le panneau. Chaque contrôle a une aide au survol ; voici la carte, les bornes des curseurs et les pièges. Notez que trois hypothèses « couple » sont codées en dur dans l'interface : la mortalité sur deux têtes en §05, la rente viagère sur deux têtes en §Longevity insurance, et l'abattement annuel d'assurance-vie de 9 200 € en §Taxes.

### Your situation

- **Deployed capital** (600 000 € à 6 000 000 €) : le capital liquide déployé, hors résidence principale et fonds d'urgence. Pour un projet Lean FIRE inférieur à 600 k€, les curseurs ne descendent pas plus bas ; il faut soit raisonner à l'échelle (en multipliant capital, dépenses et pension par un même facteur, hors abattement d'assurance-vie), soit passer par la bibliothèque ou la ligne de commande.
- **Age at retirement** (20 à 60 ans) et **Horizon** (20 à 60 ans) : l'âge au départ alimente §05 ; planifiez **au-delà** de votre espérance de vie, car passer de 40 à 50 ans d'horizon double presque la ruine ([[horizon-et-esperance-de-vie]]).
- **Net spending /yr** (12 000 € à 240 000 €) : dépenses nettes annuelles en euros constants ; la friction fiscale est modélisée à part.

### Pension & side income

- **Pension /yr (net real)** et **Pension starts in year** : la pension nette réelle et son année de début. Le montant à saisir se prépare en fourchette, entre un scénario stressé, un central « droits acquis » et le résultat du simulateur officiel ([[retraite-legale]]). C'est la deuxième sensibilité du plan après les dépenses : ne la laissez pas à zéro par fausse prudence ([[erreurs-classiques-fire]]).
- **Side income /yr** et **until year** : les revenus d'appoint temporaires des premières années, meilleure assurance anti-séquence qui existe ([[revenus-complementaires]]).
- **Pension indexation vs prices /yr** : indique comment la pension est revalorisée par rapport aux prix une fois versée. La page raisonnant en euros constants, zéro décrit une pension parfaitement indexée sur l'inflation. Un régime complémentaire ou un gouvernement peut toutefois revaloriser moins vite que les prix, voire geler, et chaque année perdue l'est pour de bon (la complémentaire des salariés du privé n'est pas indexée sur les prix par la loi, [[retraite-legale]]). À −0,5 % par an, la pension garde 82 % de son pouvoir d'achat au bout de quarante ans, et la page affiche à côté du curseur ce qu'il en reste à l'horizon. Le montant saisi plus haut reste le premier versement, en euros d'aujourd'hui. L'effet n'a rien de marginal : sur un plan d'école (1 M€ de capital, 52 000 € de dépenses annuelles, une pension de 24 000 € dès la première année sur 40 ans), la ruine passe de 21 % à 27 %.
- **Dated flows** (repli des flux datés, jusqu'à douze lignes) : accueille ce que deux curseurs ne savent pas dire. Chaque ligne porte un libellé, un montant en euros d'aujourd'hui (positif quand l'argent arrive, négatif quand il part) et une nature, ponctuelle (« once ») ou annuelle (« each year »). Un flux ponctuel entrant (héritage, vente immobilière) est investi au début de son année avec un prix de revient égal à son montant, donc sans plus-value latente. Un flux ponctuel sortant (achat, donation) est vendu sur le portefeuille et paie son impôt comme toute vente ; il change la richesse, jamais le niveau de vie. Un flux annuel (études à financer, loyer perçu) court de sa première année jusqu'à sa dernière exclue (zéro le prolonge jusqu'à l'horizon), avec sa propre dérive contre les prix. La page traduit chaque ligne en âges, marque chaque flux ponctuel sur les cônes de richesse, et l'adresse de la page transporte la liste entière.

Pourquoi ne pas saisir un héritage comme une année de revenu ? Parce que le revenu qui dépasse le besoin de l'année est perçu, puis perdu, sans jamais être réinvesti. Sur un plan de 800 000 € dépensant 26 000 € par an, un héritage de 250 000 € reçu à l'année 12 fait tomber la ruine de 36 % à 12 % saisi comme flux ponctuel. Saisi comme une année de revenu, il ne la fait descendre qu'à 33 %.

### Spending policy

C'est le cœur stratégique du panneau. **Une seule politique s'applique à la fois** : le simulateur vous fait choisir, et la règle retenue commande le montant retiré chaque année.

- **Règle fixe et aménagements** : la coupe réversible en drawdown (« Cut in downturns », 15 % de coupe divisant à peu près la ruine par deux), le déclencheur par taux de retrait courant (« Also cut above this WR »), le cliquet à la hausse (« Ratchet »), la dérive structurelle des dépenses (« Real spending drift ») et le « retirement smile » ([[depenses-en-retraite]]).
- **Guardrails** : les guardrails Guyton-Klinger avec plancher ([[guyton-klinger]]), ou les guardrails par risque de Kitces-Morningstar qui suivent le taux sûr de l'horizon restant avec plafond de hausse réglable ([[guardrails-morningstar]]).
- **Règles indexées sur la richesse** : le **pourcentage fixe du portefeuille** (« Spend % of portfolio », une part constante qui ne monte pas avec l'âge, contrairement au VPW actuariel ; [[pourcentage-fixe]], et [[vpw]] pour la table actuarielle), le pourcentage borné à la Vanguard (« Bounded % », [[plancher-plafond]]) et l'amortissement actuariel ABW/TPAW ([[amortissement-abw]]).

Le moteur, lui, connaît un ordre de priorité fixe pour qui le pilote depuis la bibliothèque : amortissement ABW/TPAW, puis pourcentage borné, puis pourcentage fixe du portefeuille, puis guardrails par risque, puis Guyton-Klinger, puis la règle fixe avec sa coupe flexible et son cliquet. Le volet « How this machine works » les détaille une à une, et la partie consacrée aux stratégies de retrait consacre un article à chacune ([[choisir-sa-strategie]]).

### Longevity insurance

La rente viagère est rangée à part des règles de dépense, car elle n'en est pas une ([[rentes-et-annuites]]). « Annuitise % of the growth sleeve » convertit la part choisie du moteur de croissance en rente indexée sur les prix et sur deux têtes, versée tant que l'un des deux vit. « Buy in year » fixe l'année de l'achat, « Insurer margin » la marge de l'assureur (10 % par défaut). La vente qui lève la prime paie son impôt comme toute autre, et le matelas n'y contribue pas. La rente n'existe qu'en §05, la seule section où la mort est tirée : sans durée de vie, il n'y a pas de longévité à assurer, et les sections à horizon fixe l'ignorent donc volontairement. Deux éléments du prix ne se règlent pas : un taux réel de 1 %, et la table réglementaire des rentiers, la TGF05, appliquée aux deux membres du couple comme l'exige un tarif unisexe. Cette table prête 31,6 ans de vie restante à 65 ans, contre 21,7 pour l'ensemble de la population. Achetée à 65 ans, la rente ne verse donc qu'environ 2,9 % de sa prime par an, marge déduite, moins que les taux de conversion affichés par les assureurs, qui portent sur une seule tête et ne suivent pas les prix. La carte « pays vs withdraws » met ce taux en face de votre taux de retrait, et c'est elle qui dit si l'achat réduit le risque de finir ruiné ou l'aggrave.

### Market model

- **μ, σ, df** : μ est la moyenne **arithmétique** réelle du moteur de croissance (le géométrique vécu vaut environ μ − σ²/2), σ l'écart-type annuel des rendements réels, et df l'épaisseur des queues (à df 5, une année catastrophique à −3 σ est environ trois fois plus probable qu'à df 30, proche de la loi normale, [[queues-epaisses]]). En mode portefeuille, ces valeurs sont pré-remplies depuis vos fonds puis **mélangées** vers le prior broad-sample (μ 4,5 %, σ 13 %, df 4, un portefeuille d'actions mondiales) à proportion de ce que l'horizon excède l'historique, jusqu'à moitié-moitié ([[rendre-monte-carlo-pertinent]]). Un prior, en statistique, est l'hypothèse que l'on retient avant même de regarder ses propres données (ici ce que le siècle des marchés suggère quand l'historique de vos fonds est trop court pour trancher seul). Ce mélange s'applique aussi aux valeurs que vous retapez à la main, avec un effet à connaître : un portefeuille peu volatil reçoit dans les modèles paramétriques une volatilité plus forte que la sienne.
- **Ancres et variantes** : « Broad-sample prior » réécrit les trois curseurs avec ces hypothèses prudentes (à ne pas confondre avec la colonne broad-sample, qui rejoue des données). « Anchor to CAPE » remplace **uniquement** la moyenne centrale par le rendement qu'impliquent les valorisations du jour ([[regles-cape]]), tout en conservant le mélange vers le prior sur la volatilité σ et l'épaisseur des queues df. S'y trouvent aussi le glidepath rising-equity ([[glidepaths]]) et les retraits mensuels (« Monthly withdrawals », qui n'agissent que sur les sections §07 et §08).

### Cash buffer

Années de dépenses en matelas (défaut 3), son rendement réel, et l'année où le rechargement s'arrête. Attention à la convention : le buffer est **prélevé** sur le capital de départ, pas ajouté ([[cash-buffer]], [[recharger-ou-pas]]).

### Taxes

- **Tax on gains** et **Embedded gain** : le taux sur les gains (32,8 % en préréglage, soit le PFU 2026 à 31,4 % plus une approximation de la PUMa) s'applique en majorant chaque vente, si bien que retirer 60 k€ nets vend plus de 60 k€ d'actifs. Il ne frappe que la part de gain, réglée par la plus-value latente du capital de départ (50 % par défaut, soit un capital qui a doublé). La charge effective part donc de cette fraction de votre taux, puis monte vers le taux plein à mesure que les gains se réalisent ([[flat-tax-et-imposition]], [[taxe-puma]]).
- **Inflation (nominal gains)** : ce curseur ne nourrit que l'impôt. La page raisonne en euros réels, mais le fisc lit des gains nominaux, si bien qu'un placement qui n'a fait que conserver son pouvoir d'achat affiche quand même une plus-value imposable à la vente (à 2 % par an pendant vingt ans, 100 € deviennent 149 €, et le gain pèse un tiers du prix de vente). Le curseur érode le prix de revient de chaque poche à ce rythme ; 2 % est la cible de la BCE et le réglage central, zéro revient à l'ancienne hypothèse, plus flatteuse, d'un impôt sur les seuls gains réels.
- **Envelopes** (repli des enveloppes) : vous pouvez nommer les montants logés en PEA et en assurance-vie, le reste étant réputé sur compte-titres. La page vide alors ces poches dans l'ordre classique français, **compte-titres d'abord, puis PEA, puis assurance-vie en dernier**, chacune à son taux propre (18,6 % de prélèvements sociaux sur les gains du PEA mûr ; 17,2 % de prélèvements sociaux plus 7,5 % d'impôt au-delà d'un abattement annuel de **9 200 € de gains**, codé en dur pour un couple, sur l'assurance-vie de plus de 8 ans), plutôt que d'appliquer un taux mixte unique ([[enveloppes-francaises]]). Nommer la structure ne vaut que 0,015 point de taux de retrait soutenable, quand passer d'une plus-value latente nulle à 50 % en vaut 0,30, soit vingt fois plus : réglez d'abord ces deux chiffres-là, et laissez les enveloppes à zéro si votre taux mixte est bien calibré.

### Simulation

Le nombre de trajectoires tirées par modèle, 2 000 par défaut et 10 000 au plus. À 2 000, le chiffre de ruine bouge d'environ ±0,7 point d'un calcul à l'autre sans que rien n'ait changé. C'est du bruit d'échantillonnage, et la première raison de ne jamais lire la deuxième décimale ([[ruine-et-probabilites]]).

::: astuce La séance type, en six gestes
1) Entrez votre situation, votre pension et vos dépenses réelles auditées ([[combien-il-vous-faut]]). 2) Lisez la bande, colonne par colonne, en séparant vos fonds, le central et les crash-tests. 3) Cliquez broad-sample et regardez §02 et §03 : le plan tiendrait-il dans les pires histoires nationales du siècle ? 4) Activez votre règle de dépense candidate et lisez §04 : le niveau de vie vécu vous convient-il dans le mauvais quart ? 5) Ouvrez §09 : combien coûterait de ramener la ruine sous votre seuil, et quel levier est le moins cher pour vous ? 6) Notez la configuration retenue et les seuils dans votre plan écrit ([[construire-son-plan]]). Durée honnête : une heure la première fois, dix minutes en revue annuelle ([[revue-annuelle]]).
:::

::: attention Les trois mésusages classiques
Pousser μ « parce que mon fonds a fait mieux » : l'historique court d'un fonds est une fenêtre favorable, pas une espérance ([[pieges-des-simulateurs]]) ; le mélange vers le prior existe précisément contre ça. Ne regarder que la colonne verte : si le plan n'est acceptable que dans le modèle optimiste, il n'est pas acceptable. Confondre les décimales avec du signal, enfin : lisez les **écarts** (entre colonnes, entre scénarios, entre leviers), jamais la deuxième décimale ([[ruine-et-probabilites]]).
:::

## Ce que la page ne fait pas

Par honnêteté de conception, plusieurs choses restent hors champ. Pas de prévision, d'abord : aucun modèle ne prédit, tous encadrent. Pas de fiscalité fine par enveloppe : un taux global ou trois poches simplifiées, sans votre historique de versements, vos abattements réels ni l'option au barème. Pas d'actifs illiquides : l'immobilier locatif se modélise en revenu, un loyer annuel dans les flux datés, puis sa vente en flux ponctuel ([[immobilier-en-retrait]]). Pas de conseil, enfin : l'outil explore des hypothèses, les décisions restent les vôtres. Le détail des modèles, des données qui les nourrissent et des réserves méthodologiques se trouve dans les deux volets pliants en bas de page, et dans [[la-machine-pofo]] pour la version approfondie.

## L'essentiel à retenir

- Deux modes : le bac à sable paramétrique, ou le mode calibré sur vos fonds, qui seul débloque les colonnes de données ; tout est en euros réels, dépenses nettes d'impôt.
- Le tableau du haut est un sélecteur : cliquez une colonne, toute la page se recalcule sous cette lentille ; planifiez sur le central, et lisez le broad-sample et la décennie perdue comme des crash-tests, pas comme une fourchette de votre risque.
- L'ordre de lecture : la bande (colonne par colonne), §02-03 (les désastres réels et la séquence), §04 (le prix vécu de la flexibilité), §09 (le prix de chaque marge).
- Pour passer du chiffre à la vie vécue, trois gestes : ouvrir d'un clic un futur sur son cône, lire en §05 qui est ruiné, solvable ou disparu à chaque âge, et poser un héritage ou un achat à sa vraie date dans les flux datés.
- Les leviers les plus puissants, dans l'ordre habituel : les dépenses et leur flexibilité, la pension et les revenus d'appoint précoces, puis seulement le portefeuille.
- Les paramètres de marché sont pré-remplis et volontairement tirés vers la prudence ; les ancres broad-sample et CAPE sont vos garde-fous, pas des options exotiques.

---

## Pour aller plus loin

- Les deux volets pliants de la page elle-même : « How this machine works » (chaque contrôle, chaque modèle) et « Method & honest caveats ».
- La version longue de la tuyauterie ([[la-machine-pofo]]), les familles de modèles ([[historique-vs-parametrique]]) et la lecture des cônes ([[lire-un-fan-chart]]).
- Le guide FIRE de la documentation de pofo (`docs/usage/fire.md` dans le dépôt) pour la ligne de commande et la bibliothèque Go.
