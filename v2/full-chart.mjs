import {editionID} from './edition.mjs'

// Fictional reader samples, in fixed chart order. Each source note begins
// with minutes before cutoff. Only the two hourly counts drive the delta.
const examples=[
  ['bread-vinyl','Vinyl swaps at the bakery','Music',[32,58],'RISING',
    'The notices give no attendance figures or evidence of swaps outside this neighborhood.',
    [76,'Bakery counter sign','A bakery invited Sunday customers to bring a record and trade it over breakfast.'],
    [18,'Record club calendar','A record club added the bakery swap to its Sunday lineup and offered a listening station.']],
  ['ticket-stitches','Ticket stubs sewn into jackets','Style',[24,39],'RISING',
    'The photos document two garments. The number of people copying the idea is unknown.',
    [93,'Mending circle journal','A mending circle sealed an old concert ticket inside a clear jacket pocket.'],
    [23,'Costume studio notes','A costume maker stitched a sleeve of ticket pockets onto a denim jacket.']],
  ['pickle-flight','A pickle flight for the lunch rush','Food',[29,37],'RISING',
    'A menu change gives no evidence of customer preference.',
    [34,'Deli lunch board','A deli put cucumber, peach and radish pickles side by side on a tasting tray.']],
  ['porch-cinema','Silent films on porch curtains','Film',[18,32],'RISING',
    'The route covers one block. Audience size and repeat screenings are unknown.',
    [71,'Film society call','A film society invited neighbors to lend their porches for short silent films.'],
    [12,'Screening map','The organizers marked a walking route between homes projecting films onto white curtains.']],
  ['book-jackets','A raincoat for a paperback','Books',[22,29],'RISING',
    'There is no durability test or evidence that the cover protects a book in heavy rain.',
    [45,'Bindery workshop sheet','A bookbinder shared a pattern for a removable paperback cover cut from a broken umbrella.']],
  ['pasta-postcards','Pasta recipes travel by postcard','Mail art',[30,26],'COOLING',
    'The display shows a selection of replies. The total number sent is unknown.',
    [81,'Kitchen exchange letter','A cooking club asked home cooks to draw a family pasta recipe on a postcard.'],
    [29,'Gallery window guide','A gallery hung illustrated recipe cards beside the pasta shapes they describe.']],
  ['chalk-shadows','Shadow portraits in sidewalk chalk','Street art',[null,21],'EMERGING',
    'There is no earlier count. The invitation does not confirm anyone took part.',
    [8,'Plaza workshop poster','A drawing group invited passersby to trace a friend’s shadow at noon and return at sunset.']],
  ['ceramic-dice','Potters roll their own dice','Tabletop',[12,20],'RISING',
    'The maker has not tested how evenly the handmade dice roll.',
    [39,'Kiln diary','A potter pressed tiny leaves into clay dice and used different glazes to mark each face.']],
  ['flower-lockers','Bouquets in station lockers','Retail',[24,19],'COOLING',
    'The announcement covers one station and one weekend.',
    [27,'Florist pickup notice','A florist added weekend bouquet pickup from lockers beside the commuter platform.']],
  ['mural-menu','A café menu drawn on a mural','Design',[15,18],'RISING',
    'The sketches show an installation at one café. The next design is undecided.',
    [66,'Artist sketchbook','A mural artist drew an empty dinner table across the wall of a café.'],
    [22,'Café window note','Staff chalked the daily specials onto the plates in the wall painting.']],
  ['socks-library','A lending library for lost socks','Community',[0,17],'EMERGING',
    'The prior hour had zero mentions. A percentage change cannot be calculated.',
    [17,'Laundry room bulletin','A laundromat set up a pegboard where customers can leave a single sock and look for its mate.']],
  ['sunset-skates','A skating route for sunset','Outdoors',[19,16],'COOLING',
    'A route announcement gives no rider count or repeat-use history.',
    [14,'Skate club route card','A skate club moved its evening loop onto the river path and added a stop at the west overlook.']],
  ['badge-buffet','A pin buffet at a vintage stall','Fashion',[9,15],'RISING',
    'The stall has shared no details on which combinations visitors chose.',
    [42,'Market stall guide','A vintage vendor laid out trays of enamel pins for visitors to arrange on borrowed lapels.']],
  ['radio-rain','Rain sounds on a neighborhood radio hour','Audio',[12,14],'RISING',
    'The listing gives no listening totals or evidence that another station used the recordings.',
    [89,'Station callout','A community radio station requested short recordings of rain on everyday objects.'],
    [16,'Programme listing','The station scheduled a sound collage of rain on a greenhouse, a tin roof and a bicycle bell.']],
  ['seed-envelopes','Seed packets with planting diaries','Gardening',[16,13],'COOLING',
    'The packets describe a trial. Germination and harvest outcomes are unknown.',
    [31,'Seed exchange instructions','A seed exchange tucked a foldout diary into each bean packet for gardeners to record the first sprout.']],
  ['receipt-comics','A comic strip on the back of a receipt','Illustration',[null,11],'EMERGING',
    'No previous count is available. One printed strip cannot establish a recurring series.',
    [6,'Print studio proof','A printmaker turned a grocery receipt into a comic about a runaway lemon.']],
  ['repair-picnic','A picnic for broken backpacks','Repair',[6,10],'RISING',
    'The supply list does not establish how many repairs will be completed.',
    [47,'Park meetup notice','A sewing group invited walkers to bring torn backpacks to a picnic with spare buckles and patches.']],
  ['moon-bread','Moon phases baked into a loaf','Baking',[11,9],'COOLING',
    'The baker showed one loaf. Other kitchens have yet to be observed trying the pattern.',
    [37,'Baker’s scoring guide','A baker cut a sequence of crescents into dough to show a lunar cycle across the crust.']],
  ['bus-bingo','Bus bingo for the ride home','Travel',[5,8],'RISING',
    'The card covers one bus route. Use on other routes is unknown.',
    [24,'Transit zine insert','A neighborhood zine printed bingo cards with landmarks visible from the evening bus.']],
  ['pocket-kites','Pocket kites at the checkout','Craft',[0,6],'EMERGING',
    'The prior count was zero. There is no comparable growth rate or evidence of repeat use.',
    [9,'Toy shop folding guide','A toy shop added a folding guide beside the till for turning a paper bag into a pocket kite.']]
]

export function fullChart(seed){
  const packet=structuredClone(seed)
  packet.attempt='full-sample'
  packet.generation=editionID(packet)
  const {generation,cutoff}=packet
  for(const source of Object.values(packet.coverage))source.generation=generation
  packet.rows=examples.map(([id,name,category,counts,status,limit,...notes],index)=>{
    const rank=index+1
    const evidence=notes.map(([minutes,title,summary],i)=>{
      const ref=id+'-note-'+i
      return {id:ref,origin:ref,topic:id,generation,observed:cutoff-minutes*60000,title,summary}
    })
    return {
      id,generation,counts:[...counts],limit,evidence,
      chart:{slug:id,name,category,rank,score:95-rank,change:'NEW',status,
        confidence_tier:'EMERGING',reason:evidence.at(-1).summary,
        started:new Date(evidence[0].observed).toISOString()}
    }
  })
  return packet
}
