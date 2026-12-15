// Fictional editorial prompts only. The ordering is a private exercise, not
// input to the Billboard. Each line gives a pitch, a watch and a reason to pass.
const examples=[
  ['Bookshop','Weekend readers','Avoid sales claims','wrap','walk','coffee',
   'Offer three mystery titles labeled by mood. Film the reveal with staff.',
   'A window-display photo walk could work if a local club joins.',
   'One recipe thread gives us little reason to address home brewers.'],
  ['Library','Adult patrons','No identifiable patrons','wrap','garden','loops',
   'Make a three-clue borrowing shelf and photograph only the books.',
   'Explore a seed exchange after a second host commits.',
   'Do not use a musical backing track with unresolved rights.'],
  ['Coffee roaster','Home brewers','No product superiority claims','coffee','wrap','notes',
   'Film a side-by-side melt test and let viewers judge the result.',
   'Pair a coffee with a mystery title if a bookseller wants to collaborate.',
   'Do not trade readable captions for an untested lettering style.'],
  ['Walking club','New walkers','Avoid publishing private addresses','walk','garden','coffee',
   'Create a colour hunt on a public route and invite original photos.',
   'Consider a garden stop if an independent public host joins.',
   'A single coffee thread offers no route or activity for walkers.'],
  ['Garden shop','Balcony growers','No promises of yield','garden','walk','loops',
   'Design a small seed exchange and ask for volunteer hosts.',
   'Explore a flower-colour walk when a second group tries the idea.',
   'Music rights are unresolved and the audience match is weak.'],
  ['Music school','Beginning players','Use original recordings only','loops','notes','wrap',
   'Record an original bass part and invite a four-bar response.',
   'Test handwritten chord labels with learners before changing the lesson.',
   'The book display offers little evidence about aspiring musicians.']
]

export function practiceBriefs(view,topics) {
  if(view.state!=='current') return []
  const byID=new Map(view.cards.map(c=>[c.id,c]))
  return examples.map(([brand,audience,exclude,pitch,watch,pass,...ideas])=>{
    const options=[pitch,watch,pass].map((id,i)=>{
      const card=byID.get(id), topic=topics.find(t=>t.id===id)
      const note=card?.notes.find(n=>n.id===card.sourceID)
      if(!note || note.observed>view.cutoff || !topic?.check)throw Error('Uncited suggestion')
      return {id,decision:['Pitch','Watch','Pass'][i],suggestion:ideas[i],
        source:note.id,trigger:topic.check}
    })
    return {brand,audience,exclude,options,deadline:view.cutoff+3600000,
      revisit:view.cutoff+48*3600000,generation:view.generation}
  })
}
