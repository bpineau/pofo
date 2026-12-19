# D'où viennent les rendements : les primes de risque

Tout ce livre repose sur une hypothèse si fondamentale qu'on oublie de la regarder : un portefeuille d'actions et d'obligations rapporte quelque chose, durablement, au-dessus de l'inflation. Sans elle, pas de règle des 4 %, pas de FIRE, rien. Cet article la sort de l'ombre et pose les trois questions qui fâchent. Pourquoi les actions rapportent-elles plus que les obligations, et les obligations plus que le cash ? Qui paie ces écarts, et pourquoi continuerait-il de payer ? Et pourquoi certains actifs (l'or en tête) ne rapportent-ils rien en termes réels sans que ce soit un défaut ?

La réponse tient en un mot, la **prime de risque**, et en une discipline : chaque ligne de votre portefeuille doit pouvoir nommer la prime qu'elle récolte et la raison pour laquelle cette prime survivra à sa propre célébrité. Après lecture, vous saurez auditer un portefeuille ligne par ligne avec cette grille. C'est la meilleure défense connue contre les produits qui promettent du rendement sans dire qui le paie.

::: cle L'idée en une phrase
Un actif ne rapporte pas parce qu'il est « bon », il rapporte parce qu'il fait mal au mauvais moment et que quelqu'un doit être payé pour accepter cette douleur. Les actions rapportent 4 à 6 points de plus que le cash précisément parce qu'elles peuvent perdre la moitié de leur valeur au moment où vous perdez votre emploi. Le rendement est le salaire du risque porté, pas une propriété magique de l'actif. C'est aussi pourquoi les primes ne disparaissent pas quand tout le monde les connaît. Les connaître n'enlève pas la douleur.
:::

## La prime actions : la plus grande, la mieux payée, la plus documentée

L'écart de rendement entre les actions et le cash (la **prime de risque actions**) est le fait empirique central de la finance. Sur plus d'un siècle, il ressort entre 4 et 6 points par an en moyenne géométrique en moyenne mondiale et aux États-Unis, même si plusieurs pays européens se situent plutôt entre 3 et 4 points au-dessus du cash ([[anarkulova-cederburg]] pour l'échantillon mondial, moins flatteur que le seul cas américain). Composé sur trente ans, cet écart multiplie par trois à six le capital final du placement monétaire. C'est le moteur de tout plan FIRE.

Pourquoi existe-t-elle ? La théorie donne une réponse précise : ce qui compte n'est pas la volatilité en soi, mais la **covariance avec les mauvais états du monde**. Les actions s'effondrent pendant les récessions, quand les revenus baissent, quand le chômage monte, quand votre voisin vend sa maison, exactement quand un euro de plus aurait le plus de valeur. Un actif qui trahit dans ces moments doit offrir une compensation élevée pour trouver preneur. S'y ajoute le **risque de désastre** : les marchés actions nationaux peuvent perdre 80 à 100 % (Allemagne 1948, Japon 1945-1949, Russie 1917), et une part de la prime rémunère ces queues rarement observées mais jamais abolies ([[queues-epaisses]], [[diversification-internationale]]).

Fait remarquable, la prime observée est même trop grosse pour la théorie standard : c'est le célèbre « equity premium puzzle » (Mehra et Prescott, 1985), toujours débattu quarante ans après. Pour le rentier, le puzzle est plutôt une bonne nouvelle épistémique : une prime que la théorie peine à justifier entièrement par le risque a peu de chances d'être arbitrée à zéro, car personne ne peut « acheter » la disparition des récessions. Les meilleures raisons de la voir persister sont structurelles. L'aversion au risque humaine ne se met pas à jour. Les horizons courts des institutions les empêchent de porter le risque long. Et le stock mondial d'épargne cherche massivement la sécurité. La prudence honnête consiste à la projeter plus basse que l'histoire (3 à 4 points au-dessus du cash aux valorisations actuelles, [[rendements-attendus]], [[valorisations-et-cape]]), pas à zéro.

## La prime de terme, la prime de crédit, et les petites monnaies

**La prime de terme** rémunère la détention d'obligations longues plutôt que de cash : le porteur accepte le risque de taux et, surtout, le risque d'inflation sur des flux nominaux fixes ([[obligations-en-retrait]]). Historiquement, elle vaut 1 à 2 points, mais c'est la prime la plus instable du catalogue. Les obligations longues ont livré un rendement réalisé somptueux pendant les quarante ans de désinflation 1981-2021, portées par la baisse séculaire des taux. Mais la prime de terme attendue (ex ante), elle, s'est comprimée jusqu'à passer négative entre 2016 et 2020, quand des obligations rendaient moins que le cash anticipé et qu'on payait pour le privilège. Elle est redevenue positive depuis. La règle pratique : la pente de la courbe des taux en donne une indication imparfaite, car elle mêle cette prime aux taux courts attendus. Un étage obligataire détenu pour son rendement ne se justifie que si elle existe ([[return-stacking]] applique ce critère à la lettre) ; détenu pour financer une échéance ou couvrir un risque, il peut s'en passer.

**La prime de crédit** rémunère le risque de défaut des obligations d'entreprises, en supplément des obligations souveraines de même maturité. Son point faible tient à sa petitesse une fois les défauts réalisés déduits : 0,5 à 1 point net au-dessus de l'État pour l'investment grade (les bonnes signatures), guère plus pour le high yield (le haut rendement), avec une corrélation aux actions qui monte en flèche dans les crises (le défaut arrive en récession). C'est pourquoi ce livre traite le high yield en faux défensif ([[faux-actifs-defensifs]], [[actifs-defensifs]]) : il empile la prime actions et la prime de crédit dans le même mauvais état du monde, au prix obligataire.

**La prime d'illiquidité** (private equity, dette privée, immobilier non coté) rémunère l'impossibilité de vendre. Elle est réelle en théorie et souvent illusoire en pratique pour le particulier : les frais des véhicules accessibles la consomment, et le lissage comptable des valorisations la maquille en basse volatilité ([[immobilier-en-retrait]] pour le cas immobilier). Pour un rentier, dont le métier est précisément de vendre régulièrement, l'illiquidité est en outre un coût de premier ordre, pas un détail.

**Les primes alternatives** (trend, carry, value) ont leur chapitre ([[global-macro]], [[managed-futures]], [[facteurs-fama-french]]). Leur particularité est d'être partiellement **comportementales** : elles rémunèrent moins un risque macro qu'une erreur persistante des autres participants (sous-réaction, recherche de loterie, contraintes institutionnelles). C'est ce qui les rend à la fois précieuses (décorrélées des mauvais états du monde) et plus fragiles (une erreur peut s'apprendre, une contrainte peut sauter).

::: figure primes-echelle
Les grandes primes unitaires, en points de rendement réel annuel au-dessus de leur référence sans risque (le cash, sauf pour le crédit mesuré en écart au-dessus des souveraines de même maturité ; fourchettes historiques avant frais de gestion et fiscalité). Le suivi de tendance, affiché brut de frais, est davantage amputé net de frais (0,8 à 1,5 point). L'or n'offre pas de prime de risque, et le cash vaut zéro au-dessus du cash par construction.
:::

::: science La décomposition après publication : McLean et Pontiff
Que devient une prime une fois publiée dans une revue académique ? McLean et Pontiff (« Does Academic Research Destroy Stock Return Predictability? », 2016) ont mesuré la réponse sur 97 anomalies. Leur rendement baisse de 26 % dès la sortie de la période étudiée, et de 58 % au total après publication (soit 32 % supplémentaires), mais il ne tombe pas à zéro. La lecture correcte est une hiérarchie de robustesse. Les primes adossées à un risque macro non assurable (actions, terme) sont les plus solides, personne ne pouvant arbitrer les récessions. Les primes comportementales à limites d'arbitrage documentées (trend, value) se compriment mais survivent, des décennies après leur publication. Les anomalies statistiques fines sans histoire de risque ni de comportement meurent, et c'était souvent du data mining ([[pieges-des-simulateurs]]). Moralité pour le plan : fonder le gros du rendement sur les primes du premier étage, doser celles du deuxième, ignorer le troisième.
:::

## Pourquoi l'or ne rapporte rien (et pourquoi on en veut quand même)

L'or est le contre-exemple pédagogique parfait. Pas de flux, pas de dividende, pas de coupon, personne à qui transférer un risque contre salaire : il n'y a pas de prime de risque de l'or, et son rendement réel séculaire est proche de zéro ([[or-en-retrait]]). Ce n'est pas un défaut caché, c'est la conséquence de sa nature. L'or n'est pas un actif de rendement, c'est une **monnaie alternative** dont le prix en euros monte quand la confiance dans les monnaies officielles baisse. On ne le détient pas pour sa prime (il n'en a pas) mais pour sa **corrélation** : il paie dans des états du monde (crises monétaires, répression financière, stagflation) où presque tout le reste trahit. Le même raisonnement, sans le millénaire d'historique, s'applique aux cryptomonnaies : zéro flux, zéro prime théorique, un pur pari monétaire et comportemental, ce qui interdit de les dimensionner comme des actifs de rendement dans un plan de retrait.

::: figure douleur-prime
Chaque actif sur les mêmes 57 années : ce qu'il a rendu dans les dix pires années des actions (horizontal, la douleur au mauvais moment) et ce qu'il a payé au-dessus du cash (vertical, le salaire). Les classes d'actifs qui prétendent à une prime s'alignent grossièrement le long d'une droite repère (le 60/40 n'étant qu'un mélange d'actions et d'obligations déjà tracés). L'or sort nettement de cette logique (+4,1 points au-dessus du repère), ce qui est une autre façon de dire qu'il ne récolte aucune prime : ce que la fenêtre lui compte est la revalorisation monétaire des années 1971-1980, pas un salaire.
:::

Le cash ferme la marche : il est l'étalon (les primes se mesurent au-dessus de lui) et rapporte, en réel, à peu près zéro sur longue période, avec de longs épisodes négatifs quand la répression financière s'en mêle ([[inflation-histoire]]). Le détenir a un rôle (la manœuvre, [[cash-buffer]]), mais il ne faut pas en attendre de rendement réel.

## L'audit de votre portefeuille, prime par prime

La grille tient en trois questions par ligne : quelle prime cette position récolte-t-elle, qui la paie, et pourquoi le paiera-t-il encore dans vingt ans ? Voici les réponses pour les huit lignes que l'on rencontre le plus souvent chez un particulier. Les niveaux ont été donnés plus haut ; ce qui compte ici est le payeur et la raison de durer, les deux choses qu'un prospectus ne dit jamais.

| La ligne | Quelle prime | Qui la paie | Pourquoi elle tient |
|---|---|---|---|
| ETF monde | Prime actions | L'économie réelle, par les profits | Personne ne peut arbitrer les récessions |
| Obligations d'État longues | Prime de terme | L'emprunteur qui veut de la dette longue | Tient quand la pente est là, la plus instable |
| Obligations indexées (linkers) | Prime de terme, sans le pari d'inflation | L'État, qui garde le risque d'inflation | Un contrat indexé ne se périme pas |
| Or | Aucune | Personne, il n'y a aucun flux | Rien à arbitrer, on achète une corrélation |
| Trend | Prime comportementale | Ceux qui sous-réagissent et les gérants contraints | Comprimée par la publication, pas éteinte |
| Fonds thématique | Aucune au-delà des actions déjà détenues | Vous, en frais | Rien à tenir, la ligne double un risque déjà porté |
| Produit structuré (capital protégé ou autocall) | Crédit bancaire et options (hausses plafonnées ou risque de perte vendu) | Vous, par les marges de structuration de l'émetteur | La prime théorique passe dans les marges et le risque émetteur |
| SCPI ou private equity grand public | Prime immobilière ou d'illiquidité | Le locataire ou le marché, mais largement captée en frais | Réelle avant frais, lourdement entamée par frais, fiscalité et illiquidité |

Les trois dernières lignes sont le vrai rendement de l'exercice. Un fonds thématique double sans compensation un risque actions déjà porté. Un produit structuré à capital protégé à l'échéance combine une obligation bancaire et une option d'achat plafonnée (souvent sans les dividendes), tandis qu'un autocall à capital non garanti vous fait vendre la protection contre les krachs (une convexité vendue : vos gains sont plafonnés, vos pertes en chute libre ne le sont pas, [[faux-actifs-defensifs]]). Quant aux SCPI, elles portent une vraie prime immobilière issue des loyers commerciaux, mais les frais d'entrée et de gestion, la fiscalité foncière et l'illiquidité en absorbent une grande part. Enfin, côté assurances explicites, vendre ou acheter une couverture extrême relève d'une autre logique, celle des primes d'assurance ([[primes-d-assurance]]). Repérer ces biais une fois pour toutes économise des années de performance.

::: exemple Le portefeuille du chapitre, audité
Le portefeuille type de ce livre (60 % actions monde, 25 % obligations dont linkers, 7,5 % or, 7,5 % trend) passe la grille sans trou. Quatre lignes, quatre réponses différentes, et une seule vraie prime de rendement, celle des actions, dosée à 3-4 points réels attendus au-dessus du cash. Les obligations achètent l'amortisseur des récessions désinflationnistes et le contrat réel des linkers ([[obligations-indexees]]), l'or achète une corrélation, le trend achète une assurance à espérance positive dans les régimes longs. Chaque ligne nomme sa prime ou son rôle, aucune ne double une autre au même moment de douleur. C'est exactement ce que « diversifié » veut dire, et la suite logique se lit dans [[pourquoi-la-diversification-marche]].
:::

## L'essentiel à retenir

- Le rendement est le salaire d'un risque porté : les actifs qui font mal dans les mauvais états du monde (actions, crédit) doivent payer une prime pour trouver preneur. Ceux qui n'en font porter aucun (cash) ou servent de monnaie (or) ne rapportent rien en réel, par construction.
- La prime actions (4-6 points historiques au-dessus du cash, 3-4 prudents en prospectif) est la mieux documentée et la plus robuste, car personne ne peut arbitrer les récessions. La prime de terme se lit dans la pente de la courbe, la prime de crédit nette est petite et mal placée.
- Les primes publiées se compriment (McLean-Pontiff, près de −60 % après publication) mais celles adossées à un risque macro ou à une limite d'arbitrage durable survivent. Les anomalies sans histoire meurent.
- L'or et les cryptomonnaies n'ont pas de prime : on peut détenir le premier pour sa corrélation aux régimes monétaires hostiles, mais aucun des deux ne se dimensionne comme un actif de rendement.
- La grille d'audit : pour chaque ligne, quelle prime, qui la paie, pourquoi encore dans vingt ans. Une ligne sans réponse est un pari ou une commission déguisée, et le portefeuille de retrait n'a de place ni pour l'un ni pour l'autre.

---

## Pour aller plus loin

- Antti Ilmanen, Expected Returns (2011) et Investing Amid Low Expected Returns (2022) : le traité de référence des primes, classe par classe.
- Mehra & Prescott, « The Equity Premium: A Puzzle » (1985) ; Dimson, Marsh & Staunton, le Global Investment Returns Yearbook (les primes sur 120 ans et 20 pays).
- McLean & Pontiff, « Does Academic Research Destroy Stock Return Predictability? » (2016) : ce que deviennent les primes publiées.
- Dans ce livre : [[rendements-attendus]] (chiffrer les primes prospectives), [[pourquoi-la-diversification-marche]] (les assembler), [[actifs-defensifs]] et [[faux-actifs-defensifs]] (les rôles sans prime et les leurres), [[primes-d-assurance]] (ce que l'on paie pour couvrir les queues), [[anarkulova-cederburg]] (la prime actions hors du seul cas américain).
