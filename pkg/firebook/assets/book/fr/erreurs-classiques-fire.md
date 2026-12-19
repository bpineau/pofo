# Les dix erreurs qui ruinent un plan FIRE

Les plans FIRE échouent rarement par malchance pure. Les marchés hostiles sont dans les modèles, et un plan bien construit en encaisse la plupart. Ce qui fait dérailler un plan, le plus souvent, ce sont des erreurs de construction, presque toujours les mêmes, documentées par vingt ans de forums, de blogs post-mortem et de littérature.

Cette page dresse la liste des dix plus meurtrières, dans l'ordre où on les rencontre en construisant un plan, avec pour chacune le mécanisme, le signe avant-coureur et la correction. Six d'entre elles se chiffrent, et l'ordre du coût n'est pas celui de la liste. La figure ci-dessous les classe. Elle se lit deux fois : avant de construire son plan, et pendant sa mise en œuvre ([[revue-annuelle]]).

::: figure cout-des-erreurs
Le coût mesuré des six erreurs chiffrables, sur un même plan de référence (1 M€, 3,5 % avec coupe de 10 % en marché baissier, 50 ans, pension à partir de l'année 20, 60/40) soumis au crash-test empirique broad-sample (60/40 domestique sur 16 pays, 1870-2020, 200 000 tirages, d'où une ruine de référence haute à 21,5 % qui n'est pas le risque central d'un portefeuille mondial). Les deux erreurs les plus chères ajoutent à elles seules 37,1 points de ruine, contre environ 26 points pour les trois autres erreurs de ruine réelle réunies (dépenses sous-estimées, taux à 4 % et fiscalité non budgétée à 39,8 k€ bruts). La pension oubliée, tracée à part en bleu, ajoute près de 10 points de ruine simulée mais se paie en années de travail superflues, pas en faillite vécue.
:::

::: cle Le fil conducteur
La plupart de ces erreurs partagent une racine : confondre la sortie d'un modèle avec une promesse, ou remplacer un plan chiffré par de l'optimisme (et parfois par une prudence mal placée). L'antidote est toujours le même : des entrées auditées, plusieurs modèles ([[pieges-des-simulateurs]]), des marges nommées, et une règle d'ajustement décidée à l'avance ([[panorama-strategies-retrait]]).
:::

## 1. Sous-estimer ses dépenses

C'est l'erreur numéro un, de loin. Le multiple de 25 à 33 l'amplifie ([[combien-il-vous-faut]]) : 250 €/mois oubliés, c'est une cible sous-estimée de ~90 000 €. Les oublis récurrents : la mutuelle santé à charge pleine, l'irrégulier (voiture, travaux, dents, vétérinaire), les impôts sur les retraits, et les dépenses de la vie **visée** (voyages, loisirs du temps libéré) plutôt que de la vie actuelle.

**Signe avant-coureur** : votre budget de rentier est inférieur à vos dépenses actuelles « parce qu'on fera attention ». **Correction** : 24 mois de relevés, irrégulier annualisé, et le budget en trois étages (plancher, confort, rêve).

## 2. Appliquer le 4 % américain à un plan de 50 ans

La règle des 4 % est calibrée sur 30 ans, aux États-Unis, sans frais ni impôts ([[la-regle-des-4-pourcents]]). Sur 45-55 ans d'horizon, en rigide, le taux historiquement sûr est plus proche de 3,25-3,5 % ([[serie-ern]]), et l'échantillon mondial est moins clément encore ([[anarkulova-cederburg]]). Partir à 42 ans sur du 25x sans marges, c'est accepter sans le savoir une probabilité d'échec à deux chiffres.

**Signe avant-coureur** : vous multipliez vos dépenses par 25 pour un départ avant 50 ans sans avoir vérifié la probabilité de ruine au-delà de 30 ans. **Correction** : dimensionner à 3-3,5 % ou compenser explicitement par des marges chiffrées (pension future, flexibilité, revenus partiels), en les donnant au simulateur plutôt qu'en les invoquant.

## 3. Ignorer la fiscalité et la PUMa

Les retraits ne sont pas nets : PFU ou prélèvements sociaux selon l'enveloppe ([[flat-tax-et-imposition]]), et pour le rentier français sans activité, la cotisation subsidiaire maladie ([[taxe-puma]]), qui peut prélever ~6,5 % des revenus du capital. Friction totale courante : 8 à 20 % du retrait brut.

**Signe avant-coureur** : votre tableur divise votre besoin net par 0,035 sans aucune ligne d'impôt ni de prélèvements sociaux. **Correction** : diviser la dépense nette par (1 - friction). À 10 % de friction, il faut retirer 11 % de plus ; à 12 %, un besoin net de 35 000 € exige 35 000 / 0,88 = 39 773 €, soit environ 39,8 k€ bruts (et non 39,2 k€) ; à 20 %, il faut retirer 25 % de plus. Attention à ne pas compter la friction deux fois, car un simulateur qui modélise la fiscalité majore déjà chaque vente du prélèvement dû. Organiser aussi les enveloppes des années à l'avance ([[enveloppes-francaises]]), car la hiérarchie PEA/AV/CTO se prépare pendant l'accumulation.

## 4. Oublier ses propres pensions

L'erreur « prudente » qui coûte des années : dimensionner comme si la retraite légale n'existait pas. Même une carrière écourtée à 45 ans produit une pension à 64-67 ans, qui arrive exactement dans les scénarios où le portefeuille fatigue ([[retraite-legale]]). Compter la pension divise souvent la ruine par 2 à 4, d'autant plus qu'on vise une ruine basse. Sur le plan de référence de la figure d'ouverture, dont la ruine de départ est déjà haute, l'oublier ajoute 9 points de ruine.

**Signe avant-coureur** : vous mettez « 0 € » en pension « par sécurité, puisque le système aura disparu ». **Correction** : relevé sur [info-retraite.fr](https://www.info-retraite.fr), estimation prudente (décote comprise), puis saisie dans le plan comme un revenu différé, avec son âge de démarrage.

## 5. Confondre rendement moyen et rendement vécu

Un portefeuille « à 7 % en moyenne » ne donne pas 7 % à un retraité qui retire : l'ordre des rendements compte autant que leur moyenne ([[sequence-des-rendements]]), et le frein de volatilité ampute le rendement composé ([[rendements-arithmetiques-geometriques]]). C'est l'erreur conceptuelle centrale du sujet ; elle fait croire qu'un bon portefeuille d'accumulation est automatiquement un bon portefeuille de retrait.

**Signe avant-coureur** : vous projetez votre capital dans un tableur avec un taux annuel fixe de 6 ou 7 % sans simuler de mauvais débuts. **Correction** : penser en séquences, pas en moyennes ; tester son plan contre des marchés baissiers précoces, ce à quoi sert un stress de séquence ; envisager les protections spécifiques à la fenêtre fragile ([[glidepaths]], [[cash-buffer]]).

## 6. Le portefeuille mono-régime

100 % actions parce que « à long terme ça monte toujours », ou l'inverse, 60 % de fonds euros parce que « c'est sûr ». Les deux ignorent que les régimes de marché existent ([[regimes-de-marche]]). Le tout-actions encaisse des décennies perdues en termes réels (Japon 1990, monde 2000-2009) au pire moment. Dans notre plan de référence, sur cinquante ans, il ne ruine pas plus souvent que le 60/40, mais il impose trois années de budget coupé de plus, et ces années-là se vivent. Le tout-obligataire, lui, se fait dévorer par une décennie d'inflation (années 1970, 2022). Mesuré sur le plan de référence, c'est l'erreur la plus chère de la page. Variante déguisée du même piège, le portefeuille « qui vit de ses dividendes » n'est pas plus sûr, car un dividende se coupe en crise, reste un retrait forcé sur votre propre capital et subit en compte-titres français l'impôt sur 100 % du flux au lieu de la seule part de gain ([[faux-actifs-defensifs]]). Un portefeuille de retrait doit survivre aux **quatre** régimes croissance/inflation, pas au plus probable ([[portefeuilles-tous-temps]], [[actifs-defensifs]]).

**Signe avant-coureur** : l'ensemble de votre portefeuille dépend d'un seul scénario macroéconomique (croissance sans inflation ou taux réels positifs), ou d'une poignée de titres concentrés. **Correction** : diversification par régime (actions mondiales, duration, or et/ou linkers, éventuellement des [[managed-futures|managed futures]]), et un test explicite contre inflation persistante et décennie perdue.

## 7. Tout miser sur la flexibilité

« Si ça va mal, on dépensera moins. » Vrai, utile, mais borné. La recherche ([[flexibilite-realite]], ERN volets 23-25) montre que la flexibilité réaliste (10-20 % de baisse, tenable quelques années) vaut environ 0,3 à 0,5 point de taux de retrait dans ces tests, guère davantage, car les mauvaises séquences durent parfois plus de dix ans. Une flexibilité de 40 % « sur le papier » n'existe pas si le plancher est en réalité à 90 % du budget. Mesurée, cette erreur est l'une des deux plus chères de la page, parce qu'elle sert à justifier un taux de retrait plus élevé, et que ce taux, lui, est bien réel.

**Signe avant-coureur** : vous justifiez un retrait de 4,5 % en déclarant que vous couperez 30 % en cas de crise, sans avoir listé les lignes supprimées. **Correction** : chiffrer le plancher réel (celui qu'on tient **cinq** ans, moral compris), et l'inscrire dans une règle décidée à l'avance ([[plancher-plafond]], [[guardrails-morningstar]]) plutôt que dans une intention.

## 8. Se raconter le simulateur

Toutes les variantes du même biais : choisir le modèle qui donne la réponse désirée, souvent le plus optimiste (le backtest historique de son propre portefeuille), relever l'hypothèse de rendement « parce que le S&P a fait 10 % », arrondir la ruine de 8 % à « environ zéro », relancer jusqu'à obtenir un bon chiffre. Le simulateur cesse alors d'être un instrument pour devenir une machine à se donner raison ([[monte-carlo-forces-faiblesses]], [[lire-un-fan-chart]]).

**Signe avant-coureur** : vous modifiez un curseur de rendement ou vous changez de simulateur jusqu'à voir s'afficher un taux de succès supérieur à 95 %. **Correction** : lire plusieurs modèles côte à côte, et d'abord ceux qui vous déplaisent. Un modèle seul n'est qu'une opinion, l'écart entre plusieurs est l'information ([[historique-vs-parametrique]]). Planifier sur le central, puis passer le broad-sample (un 60/40 domestique du siècle, qui ignore votre portefeuille) et la décennie perdue (un long marché baissier synthétique) comme des crash-tests à tenir, pas comme des scénarios improbables ni comme une fourchette de votre risque.

## 9. Négliger le facteur humain

Le plan financier parfait d'une vie qu'on n'a pas préparée : identité, structure des journées, couple qui n'a pas les mêmes envies ([[couple-et-famille]]), isolement social. C'est l'échec le plus fréquent en pratique, et le mieux documenté par les témoignages ([[temoignages-fire]], [[sens-et-identite]]) ; il ramène des gens au bureau en deux ans, non par besoin d'argent mais par vide. Symétriquement : l'incapacité psychologique à **dépenser** le capital accumulé, qui fait vivre des multimillionnaires comme des étudiants ([[psychologie-du-retrait]]).

**Signe avant-coureur** : vous passez dix heures par semaine sur votre tableur financier, mais vous ne savez pas décrire une semaine ordinaire de votre vie sans emploi. **Correction** : prototyper la vie visée avant le départ (congé sabbatique, temps partiel), avoir un « vers quoi » et pas seulement un « loin de », et décider à l'avance des règles de dépense comme on décide des règles de retrait.

## 10. Le départ irréversible mal daté

Deux erreurs symétriques. Partir trop tôt sur un plan tendu, au sommet d'un marché cher ([[valorisations-et-cape]]), sans avoir vérifié qu'il survivrait à un krach immédiat de 40 %. Et l'inverse, plus sournois : « une année de plus » répétée cinq fois ([[une-annee-de-plus]]), parce qu'aucun chiffre ne semble jamais assez sûr, alors que chaque année de vie active en bonne santé est le seul actif strictement non renouvelable du plan.

**Signe avant-coureur** : votre cible est déjà atteinte, mais vous repoussez la date chaque année « pour un peu plus de marge », ou au contraire vous démissionnez sur une hausse boursière récente sans test de krach immédiat. **Correction** : des critères de départ écrits à l'**avance** (cible atteinte à X %, ruine sous Y % dans les modèles pessimistes, plancher tenable, projet de vie prototypé), puis s'y tenir dans les deux sens.

## La check-list anti-erreurs

À parcourir avant le départ, puis chaque année :

- [ ] Dépenses fondées sur 24 mois de relevés, irrégulier annualisé, mutuelle comprise
- [ ] Fiscalité et PUMa intégrées (dépense nette divisée par 1 moins la friction, ou calcul précis)
- [ ] Pensions légales estimées et données au simulateur en revenu différé
- [ ] Taux de retrait cohérent avec l'horizon (3-3,5 % rigide au-delà de 40 ans d'horizon, ou marges explicites)
- [ ] Portefeuille testé contre les quatre régimes, pas seulement le scénario central
- [ ] Plancher de dépenses chiffré et réaliste ; règle d'ajustement écrite
- [ ] Ruine acceptable dans le modèle central ; crash-tests broad-sample et décennie perdue passés à un prix accepté
- [ ] Buffer de liquidités dimensionné et règles de consommation/recharge décidées ([[cash-buffer]], [[recharger-ou-pas]])
- [ ] Projet de vie prototypé ; accord du conjoint sur le budget et sur la vie
- [ ] Critères de départ écrits, avec date de revue

::: terrain Ce que disent les post-mortem
Les récits d'échec publiés sur les forums FIRE ont une constante frappante : ils disent rarement « les marchés m'ont ruiné ». Ils disent « j'avais sous-estimé mes dépenses de 30 % », « le divorce a coupé le capital en deux » ([[couple-et-famille]]), « je me suis ennuyé et j'ai brûlé du cash en projets », « je n'avais pas vu la fiscalité ». Les marchés sont dans les modèles ; ce sont les entrées et la vie qui n'y étaient pas. C'est une bonne nouvelle : ces erreurs-là se corrigent avant de partir.
:::

---

## Pour aller plus loin

- Early Retirement Now, volet 26 (« Ten things the "Makers" of the 4% Rule don't want you to know ») et volet 50 (« Ten things the "Makers" of the FIRE movement don't want you to know ») : les angles morts du mouvement par son meilleur analyste ([[serie-ern]]).
- La construction de la cible, poste par poste : [[combien-il-vous-faut]].
- La revue annuelle qui maintient le plan honnête ([[revue-annuelle]]) ; et quand s'inquiéter vraiment ([[quand-s-inquieter]]).
