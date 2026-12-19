# Le retrait par amortissement (ABW/TPAW) : l'approche actuarielle

Demandez à un économiste académique comment consommer un patrimoine sur une vie. Il ne citera ni Bengen ni Guyton-Klinger. Il partira du modèle de cycle de vie de Samuelson et Merton, et en tirera une règle simple qui s'en inspire. Chaque année, consommez la rente actuarielle de votre richesse **totale** (le portefeuille plus la valeur actualisée de vos revenus futurs) sur votre horizon restant, aux rendements attendus du moment. Cette prescription a un nom dans la communauté FIRE, l'ABW (« Amortization Based Withdrawal »). Elle a aussi une incarnation aboutie, le TPAW (« Total Portfolio Allocation and Withdrawal ») de Ben Mathew, un outil de planification gratuit devenu la coqueluche des Bogleheads.

C'est la règle que la littérature récente préfère. Elle évite de laisser mourir son détenteur sur une montagne d'or et ne s'épuise pas avant l'horizon (à condition que le capital liquide couvre bien les années avant la pension). Elle s'ajuste par petites touches continues, là où les guardrails (les garde-fous) procèdent par à-coups de −10 %. Et elle intègre d'emblée les pensions, les legs et les valorisations. C'est aussi une règle exigeante. Son revenu suit les marchés, et elle ne s'exécute pas sans outil.

Cet article la traite à fond. D'abord la mécanique, le crédit immobilier à l'envers, recalculé chaque année. Puis ses fondations théoriques, les quatre paramètres qui la personnalisent (rendement, horizon, legs, pente) et ses pathologies. Enfin la comparaison avec les guardrails, et sa mise en œuvre concrète.

::: cle La règle en une image
Un crédit immobilier calcule la mensualité qui rembourse exactement un capital sur une durée, à un taux donné. L'ABW retourne la formule. Votre portefeuille est le « prêt » que la vie vous a consenti, et le retrait de l'année est la mensualité qui l'épuiserait **exactement** sur vos années restantes, au rendement attendu du moment. Cette mensualité se recalcule chaque 1er janvier, sur le capital réel, avec l'horizon raccourci d'un an et les attentes du moment. Tout ce qui arrive (krach, boom, inflation, une année de plus) est absorbé en douceur par le calcul suivant. C'est un plan qui se replanifie tout seul, indéfiniment.
:::

::: admin Mode d'emploi
- **Le taux ne s'applique pas au portefeuille, mais à la richesse totale.** Portefeuille, plus la valeur actualisée des pensions et revenus futurs, moins la valeur actualisée du legs visé et des grosses dépenses programmées. C'est la différence de fond avec toutes les règles précédentes, et elle explique pourquoi l'ABW sert davantage avant la pension : il consomme par anticipation une richesse déjà acquise, simplement pas encore versée.
- **Indexation.** Rien à indexer, la re-cotation annuelle absorbe l'inflation. À une condition d'implémentation stricte : travailler en euros constants d'un bout à l'autre du calcul, pour le rendement g du portefeuille comme pour le taux sans risque réel qui actualise les pensions.
- **Fréquence.** Annuelle : une revue par an suffit, même si une version mensuelle reste possible en convertissant taux et horizon en mois.
- **Paramètres.** g (le rendement réel attendu, décoté de 0,5 à 1 point), n (l'horizon au quantile prudent), le legs visé et la pente de consommation. Aucun seuil de déclenchement : la règle est continue, il n'y a rien à franchir, donc rien à calibrer de ce côté.
- **Plancher.** La règle brute est conçue pour ne pas épuiser le portefeuille avant l'horizon (vérifiez tout de même que le capital liquide paie chaque année avant l'arrivée des pensions), mais elle peut parfaitement servir un revenu trop bas. Le plancher reste donc à vérifier, sur la distribution du revenu servi et non sur la ruine, qui vaut zéro par construction.
- **De tête.** Non, et c'est assumé : il faut un tableur ou un outil. La formule est celle du VPW appliquée à la richesse totale, R = W × g / (1 − (1+g) puissance −n) en fin d'année (ou divisée par 1 + g pour un retrait en début d'année), mais les trois lettres demandent chacune un calcul préalable.
:::

## La mécanique, pas à pas

La formule est celle du VPW ([[vpw]]) : en fin d'année, retrait = W × g / (1 − (1+g)^(−n)) ; en début d'année, comme dans la figure et l'exemple ci-dessous parce qu'on vit du retrait pendant l'année, on divise le résultat par (1 + g), ce qui déplace ici le taux de 4,04 % à 3,91 %. Ce qui change, c'est le contenu des trois lettres. Et chaque changement est un gain de réalisme.

**W n'est pas le portefeuille. C'est la richesse totale.** L'ABW ajoute au portefeuille la **valeur actualisée de tous les flux futurs** : les pensions à venir ([[retraite-legale]]) et les revenus d'appoint programmés, moins les dépenses exceptionnelles prévues. En bonne finance actuarielle, et dans TPAW Planner lui-même, une pension garantie d'État et indexée sur l'inflation ne s'actualise **jamais** au rendement risqué attendu du portefeuille, mais au **taux sans risque réel** (celui des obligations indexées, de l'ordre de 1 % réel). Prenons un couple de 47 ans, avec 1,4 M€ de portefeuille et 20 000 €/an de pensions nettes de 67 à 99 ans. Actualisée au taux sans risque réel de 1 %, cette pension pèse environ **450 000 €** dans la richesse totale. Par simplification et par prudence, certains simulateurs à taux unique (dont pofo dans sa politique d'amortissement, qui sert de base à la figure et à l'exemple chiffré ci-dessous) actualisent tous les flux au seul taux amorti g (3,2 % réel) : la même pension n'y pèse alors que ~220 000 €, soit moitié moins, ce qui donne un retrait de départ plus prudent. Dans les deux cas, le « pont de pension » bricolé du VPW devient un simple terme de la formule, et le retrait est plus élevé avant la pension, car on consomme par anticipation une richesse déjà acquise. C'est le lissage de consommation que les économistes prescrivent depuis Modigliani.

::: figure richesse-totale
La pension est un actif, même si aucun relevé ne l'affiche (actualisée ici au taux unique prudent de 3,2 % réel comme dans un moteur simplifié ; au taux sans risque réel de 1 %, elle pèserait ~438 k€, soit le double). La pension seule relève la base de +14 % ; après soustraction du legs visé (−41 k€), le retrait net de l'année monte de +12 % (67,6 k€ contre 60,6 k€). Les deux barres décrivent le même ménage au même instant : seule la définition de sa richesse change.
:::

**g n'est pas gravé. C'est le rendement attendu du moment.** Là où le VPW fige 5 % réel pour l'éternité, l'ABW branche l'estimation courante, les rendements prospectifs ([[rendements-attendus]]). Dans sa meilleure version, il l'ancre aux valorisations (g actions ≈ 1/CAPE, [[regles-cape]], [[valorisations-et-cape]]). En marché cher, la rente se calcule sur 3 % et la règle dépense prudemment d'elle-même. En marché purgé, elle se calcule sur 5,5 % et elle ose davantage. C'est la ligne de partage avec le VPW, déjà discutée : la justesse conditionnelle contre la robustesse d'une table gravée.

**n n'est pas « jusqu'à 100 ans par convention ». C'est votre horizon choisi**, au quantile prudent du dernier survivant ([[horizon-et-esperance-de-vie]]). Le paramètre de legs, décrit plus bas, peut ensuite le prolonger ou le raccourcir.

Le TPAW ajoute la touche mertonienne finale. La richesse totale inclut une grosse « obligation implicite », car la pension actualisée est un actif sans risque de marché. L'**allocation** se raisonne donc sur le total. Reprenons le couple : 1,4 M€ de portefeuille à 70 % d'actions, plus ~450 000 € de pension actualisée au taux sans risque de 1 % (ou ~220 000 € dans un moteur prudent à taux unique), ramènent l'ensemble à ~53 % d'actions (60 % à taux unique). Autrement dit, le quadragénaire à pension future peut porter plus d'actions dans son portefeuille visible qu'il ne le croit, à risque total égal. Allocation et retrait sortent du même calcul. D'où le nom, « Total Portfolio ».

::: figure abw-1966
Le millésime 1966, le pire de la littérature, vécu sous ABW (sans pension et à g fixe) et sous retrait fixe. En haut, les deux capitaux : le fixe s'épuise un an avant la fin de l'horizon, l'ABW atterrit sur zéro exactement le jour prévu, parce que la formule vise ce jour-là depuis le premier janvier. En bas, les deux revenus : l'ABW part 27 % plus haut, respire fort dans la décennie hostile (1974, marché réel à −22,7 %, rente recalculée à −25 %), culmine à 60 k€ en 1994 et finit à 56 k€ en 1995. **Aucune falaise, jamais de tas d'or, et 100 k€ de vie servie en plus au total.** La contrepartie est visible à l'œil nu : ce revenu-là bouge, d'où les pensions actualisées et le lissage d'affichage que la doctrine ajoute.
:::

## Les quatre paramètres qui font VOTRE version

**1. Le rendement g, et sa marge de prudence.** Le débat est classique. On peut brancher le rendement attendu **central** : la rente est alors juste en espérance, et les déceptions se paient en baisses de revenu futures. On peut aussi le **décoter** de 0,5 à 1 point : la rente est un peu basse en espérance, mais les bonnes surprises se paient en hausses, et c'est le sens que l'on préfère. La pratique TPAW et la logique de ce livre penchent pour la décote légère. Elle transforme la distribution du revenu, de « symétrique autour du plan » en « plancher probable, plus des bonnes surprises ». C'est psychologiquement bien meilleur ([[psychologie-du-retrait]]).

**2. L'horizon n et le legs.** Viser zéro à l'horizon est le réglage par défaut. Pour transmettre, on soustrait de W la valeur actualisée du legs visé. Léguer 300 000 € réels dans trente ans revient à amortir W diminué de leur valeur actualisée, soit environ 115 000 € au g de 3,2 % réel. Le legs devient ainsi un **choix** chiffré, pas un résidu accidentel ([[succession-et-transmission]], [[depenses-en-retraite]]). Pour la longévité au-delà de n, la réponse est la même que pour le VPW : une rente en fin de parcours ([[rentes-et-annuites]]), ou un n pris au 90e percentile, qui laisse tout de même une chance sur dix de vivre au-delà.

**3. La pente de consommation (« spending tilt »).** Le TPAW permet d'**incliner** la rente. On consomme plus au début, dans les années actives, quand la santé permet encore les projets, contre moins à la fin. Ou l'inverse. Une pente de −0,5 %/an approche la baisse des dépenses réelles avec l'âge ([[depenses-en-retraite]] ; le sourire complet demande une remontée tardive) et relève le retrait initial de 6 à 9 % selon l'horizon. C'est l'argument « Die With Zero », rendu paramétrable et réversible.

**4. Le lissage d'affichage.** L'ABW brut se recalcule chaque année, donc son revenu bouge chaque année. Les implémentations sérieuses ajoutent un amortisseur : moyenner la richesse sur 12 mois, ou n'appliquer que la moitié de l'écart vers la nouvelle rente. Attention, un revenu lissé peut, après un gros krach, demander plus que le capital ne le permet : il se teste en simulation comme une règle à part. Ce sont les techniques de la famille proportionnelle ([[pourcentage-fixe]]), employées pour les mêmes raisons.

## Les pathologies de l'ABW

Comme toutes les règles du panorama, l'ABW a ses points aveugles, au nombre de trois, qui appellent chacun une parade simple.

**Le mur de l'horizon (n = 0).** La formule consomme délibérément tout le capital (hors legs réservé) à la date choisie. Si vous survivez au-delà de n, le portefeuille est à zéro par construction. Deux parades résolvent le problème : passer sur un **horizon glissant** qui se recalcule chaque année d'après la table de survie (à la manière des RMD américains, sans jamais tomber à zéro), ou convertir une fraction du capital en rente viagère vers 80 ans pour assurer la queue de longévité ([[rentes-et-annuites]]).

**Le risque d'illiquidité avant la pension.** Quand W intègre une grosse pension différée, surtout actualisée au taux sans risque réel de 1 %, l'annuité tirée sur W reste entièrement financée par le seul portefeuille liquide pendant la phase à découvert. Après un krach précoce, la formule peut alors prescrire un retrait supérieur à ce que le capital liquide supporte jusqu'à 67 ans, et vider le portefeuille **avant** l'arrivée de la pension. La parade est double : vérifier chaque année que le capital liquide couvre bien le pont jusqu'à la pension, et plafonner le prélèvement (ou retenir une actualisation prudente) tant que la pension n'est pas encore versée.

**Le glidepath inversé du portefeuille financier (TPAW).** Garder une allocation cible constante sur la richesse totale oblige à ajuster la part d'actions du seul portefeuille financier à mesure que le poids relatif de la pension actualisée évolue. Au départ, la pension future fait office d'obligation implicite et autorise plus d'actions ; si le portefeuille chute, la pension pèse encore plus lourd dans W et la formule pousse à renforcer les actions au creux, avant de les réduire quand le portefeuille grossit. Ce pilotage est rationnel sur le papier, mais il exige un outil et une discipline comportementale à toute épreuve.

::: science Pourquoi la littérature la préfère
Trois arguments reviennent.

1. **La cohérence.** C'est la seule famille dérivée d'un modèle de décision, le cycle de vie de Merton (1969, le socle présenté dans [[theorie-du-cycle-de-vie]]), qui applique à la consommation le cadre d'utilité posé dans [[decider-sous-incertitude]]. Les autres règles ne sont que des heuristiques testées après coup. Ici, chaque propriété s'explique et chaque paramètre a un sens.
2. **L'avantage** sur les critères modernes. Dans les comparatifs (Morningstar sur les RMD et leurs cousins réglementaires, les travaux Bogleheads et TPAW, ERN sur les règles actuarielles), l'amortissement sert en général une consommation totale parmi les plus élevées pour une ruine quasi nulle, sans falaise ni cascade de coupes. Ses ajustements restent continus et souvent petits, de l'ordre de ±3-6 %/an hors crise, contre les marches de ±10 % des guardrails.
3. **L'absence de mémoire morte.** Comme les règles CAPE, l'ABW ne dépend que de l'état présent : aucun « retrait de référence » historique ne vient fossiliser une décision de l'an 1 ([[regles-cape]]).

Le prix est connu. Le revenu suit les marchés, et la règle exige un outil et des hypothèses. Cette dépendance au modèle est son talon d'Achille assumé ([[pieges-des-simulateurs]]).
:::

## ABW contre guardrails : le match des deux finalistes

Les deux familles gagnantes du panorama ([[panorama-strategies-retrait]]) méritent une comparaison directe, critère par critère :

| Critère | [[guardrails-morningstar|Guardrails]] | ABW/TPAW |
|---|---|---|
| Revenu au quotidien | **Stable** entre les franchissements (le confort du fixe) | Variable chaque année (amorti, mais variable) |
| Forme des ajustements | Marches de ±10 %, rares, après franchissement | Petites touches continues (±3-6 %) |
| Falaise / cascade | Possibles si mal bornés (plancher obligatoire) | Pas de seuil propre à la formule brute, mais de fortes baisses restent possibles |
| Consommation totale | Bonne | La plus élevée du panorama |
| Legs | Résiduel, dispersé | Choisi, paramétré |
| Pensions, valorisations | Via l'indicateur par risque (bien) | Natives dans la formule (mieux) |
| Gouvernance | Trois seuils écrits, revue annuelle | Un outil à faire tourner, des hypothèses à assumer |
| Profil psychologique servi | « Je veux mon revenu, touchez-y le moins possible » | « Je veux consommer juste, j'accepte que ça respire » |

La dernière ligne est la vraie ligne de partage. Elle est personnelle, pas technique. Les guardrails vendent la stabilité du revenu et la facturent en à-coups rares mais brutaux. L'ABW vend l'optimalité de la consommation et la facture en variabilité permanente mais douce. Un ménage au plancher de dépenses élevé et au tempérament anxieux vivra mieux sous guardrails. Un ménage élastique et à l'aise avec les chiffres vivra mieux sous ABW. L'hybride est légitime aussi : l'ABW pour le calcul de référence annuel, avec un corridor de ±10 % autour pour l'affichage du budget. Beaucoup de praticiens TPAW font exactement cela.

## Mettre l'ABW en œuvre, et un exemple

Le calcul de l'année tient en quatre gestes, les mêmes dans un tableur que dans un simulateur. On valorise le portefeuille **après** l'impôt qu'un retrait déclenche ([[flat-tax-et-imposition]]). On y **ajoute** la valeur actualisée des pensions et revenus futurs, et on retranche celle du legs visé. On fixe g au rendement géométrique attendu, décoté de la marge choisie, ancré aux valorisations si l'on suit cette école ([[regles-cape]], [[rendements-arithmetiques-geometriques]]). On calcule enfin l'annuité sur le nombre exact d'années restantes, sans arrondir l'horizon à la décennie. Le tableur suffit pour servir l'année en cours. Le simulateur sert à autre chose, dérouler ces quatre gestes des milliers de fois sur des futurs tirés au sort, pour voir ce que la règle ferait vivre avant de s'y engager.

Trois exigences envers l'outil, quel qu'il soit. D'abord, l'ABW doit y être une politique de dépense à part entière, avec ses paramètres exposés : horizon, legs, flux futurs actualisés, rendement supposé. Il remplace le retrait fixe, le flex ou les guardrails, il ne s'empile pas dessus. Comparer deux règles demande donc deux passages, sur le même plan et les mêmes hypothèses de marché. Ensuite, le taux d'échec ne veut plus rien dire ici. Appliquée au seul capital liquide, une règle actuarielle ne s'épuise pas par construction (en présence d'une grosse pension future dans W, il reste toutefois à vérifier que le portefeuille liquide ne se vide pas avant son arrivée), et lire son 0 % comme une victoire est le contresens de toute cette partie. Ce qui compte est la distribution du niveau de vie servi année après année, confrontée à votre plancher de dépenses ([[flexibilite-realite]]). Enfin, un chiffre isolé vaut moins qu'une position relative. Placer les règles candidates sur un plan qui croise ruine et variabilité du revenu montre d'un coup d'œil ce que chacune achète, et l'ABW s'y loge en général dans le coin ruine quasi nulle et variabilité moyenne. Peu d'outils vont jusque-là : TPAW Planner est l'implémentation de référence, et pofo en propose une politique équivalente ([[la-machine-pofo]]).

::: exemple Une année d'ABW, chiffres en main
Solène et Marc ont 49 ans. Leur horizon va jusqu'à 99 ans, soit 50 ans. Le portefeuille vaut 1,55 M€ (valorisé net de son impôt latent), les pensions nettes d'impôt et de prélèvements sociaux valent 19 000 €/an à partir de 67 ans, et le legs visé 200 000 € réels dans cinquante ans (valeur actualisée ~41 000 €). Le rendement décoté g est de 3,2 % réel, net de frais et de l'impôt des gains à venir. Actualisées au taux sans risque réel de 1 %, les pensions pèseraient ~438 000 € ; dans la simplification prudente à taux unique de la figure ci-dessus (3,2 % réel), elles comptent pour ~221 000 €.

La richesse à amortir vaut donc 1 550 + 221 − 41 = 1 730 000 €. La formule de fin d'année sur 50 ans à 3,2 % donnerait 4,04 % de W (69 800 €) ; divisée par (1 + g) = 1,032 pour un versement en début d'année, la rente ressort à 3,91 % de W, soit **67 600 €**. Le portefeuille étant valorisé net de son impôt latent, et g net de l'impôt futur, c'est un budget net : il n'y a pas d'impôt à retrancher une seconde fois.

L'année suivante ouvre deux mondes. Si le marché fait −18 %, cela représente un écart de −20,5 % par rapport au +3,2 % attendu, auquel s'ajoute le retrait déjà prélevé en début d'année : le portefeuille tombe à 1,216 M€, si bien que W passe à 1,40 M€ (malgré la pension qui reste intacte et gagne un an d'actualisation). À n = 49, la rente ressort à ~55 200 €, soit −18 %. L'amortissement ne protège donc pas du choc, il en étale seulement les conséquences. Ce qui l'amortit vraiment, c'est la part adossée de la richesse totale, et elle ne pèse ici que 16 % (elle amortirait davantage avec une pension actualisée au taux sans risque). Le même krach chez un ménage dont la pension actualisée fait la moitié de la richesse ne coupe la rente que de moitié moins.

Si le marché fait +12 %, la rente monte à ~72 800 €, soit +8 %. Dix ans de ce régime donnent un revenu qui respire de ±5-8 % par an autour d'une pente choisie, jamais de falaise, jamais de cliquet. Et le legs de 200 000 € reste un objectif que la formule réévalue chaque année, pas une somme garantie.
:::

## L'essentiel à retenir

- ABW = la rente actuarielle recalculée chaque année. Le retrait est l'annuité de (portefeuille + pensions actualisées au taux sans risque réel − legs visé) sur l'horizon restant, au rendement attendu du moment. C'est le modèle de cycle de vie des économistes rendu exécutable. Le TPAW en est l'incarnation outillée, allocation comprise.
- Ses propriétés sont uniques : ni épuisement prématuré (tant que le pont liquide avant la pension est vérifié) ni mort sur un tas d'or, des ajustements continus et doux, des pensions, legs et valorisations intégrés d'emblée, aucune mémoire morte. D'où la préférence de la littérature récente.
- Ses quatre paramètres personnels : g (décotez de 0,5 à 1 point, pour un plancher probable et des bonnes surprises), n (90e percentile du dernier survivant), le legs (un choix chiffré) et la pente (le sourire des dépenses, rendu paramétrable).
- Son prix : un revenu qui respire (±3-8 %/an) et une dépendance au modèle assumée. L'outil est obligatoire, les hypothèses sont à auditer, et le lissage d'affichage est recommandé.
- Face aux guardrails, c'est la stabilité contre l'optimalité, un choix de tempérament plus que de technique, et l'hybride reste légitime. La décision finale se prend dans [[choisir-sa-strategie]], après avoir fait tourner les deux règles sur le même plan et comparé les revenus servis, jamais les taux d'échec.

---

## Pour aller plus loin

- Ben Mathew, le planificateur TPAW ([tpawplanner.com](https://tpawplanner.com), gratuit) et le fil « Total portfolio allocation and withdrawal » sur Bogleheads : la doctrine complète et l'outil.
- Merton, « Lifetime Portfolio Selection under Uncertainty » (1969) et Samuelson (1969) : les fondations ; Irlam (aacalc) pour les versions numériques modernes.
- Bogleheads wiki, « Amortization based withdrawal formulas » : les formules et variantes.
- Early Retirement Now sur les règles actuarielles et la critique de « Die With Zero » (volet 60) ([[serie-ern]]).
- Dans ce livre : [[vpw]] (le cousin à table gravée), [[regles-cape]] (le même esprit côté valorisations), [[guardrails-morningstar]] (le finaliste adverse), [[choisir-sa-strategie]] (le verdict).
