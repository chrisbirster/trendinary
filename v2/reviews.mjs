// Add new revisions as new records. Never reuse a key for a different head.
const repo='https://github.com/chrisbirster/trendinary'
const baseline='cade01bc20ded064be60e2f50c224532d39ca2af'
const recovery='541cde1f4e76b81a9803159a0e83eeb4770b002e'
const fullChart='a298ddd3de6bbcd91ba2b6b9f8327bc47ff6c09d'
const audit='16ca50e842ce0a6bc9cb5718738c9c879618fc11'
const reader='b5a168c13591cacd13832f9aea26cbe52c238300'
const acceptance='3bd3516c7756c1071f210b96ce8f2f35880e32ab'
const study='22901f98165af287144443b1554d5fb5998470fb'
const diagnostic='d03ec144de1df69211ec31748e72db1b55df9a95'
const preview='10380dac2414ae918ddb3d4c5e1e038be90fd4f2'
const draft='Draft targeting dev · conflicts reported · CI and Branch flow failed. Recheck GitHub before sign-off.'
export const reviews=[
  {title:'Reader · inspect the change and its source',head:reader,ids:['05.1','05.2','06.1','08.1'],
    status:'Branch check · fictional reader only. Testing the interface does not complete the human study.',
    link:'/#reader',label:'Open reader',
    steps:[
      ['Choose Current. Open the first book topic’s evidence.','The hourly count goes from 29 to 48. The library bulletin is dated 08:34 UTC. Sales remain unknown.'],
      ['Choose Watch. Switch to Earlier. Return to Current and select Watch again.','At 08:00 the count goes from 20 to 29. The later bulletin and choice are absent. Returning restores Watch and a second click undoes it.'],
      ['Choose Three examples at 390 × 844. Open the bus-map item.','Three moves fit before scrolling. One tap opens the notice. The first sighting has unknown momentum.']
    ]},
  {title:'Edition · freeze the chart across failures',head:reader,ids:['04.1','05.3','16.2','16.5'],
    status:'Branch check · in-memory model only. Real scanner parity, durable recovery and load remain open.',
    link:'/compare',label:'Open comparison',
    steps:[
      ['Choose Edition replay and Current. Expand rank one.','The two projections agree on six positions and all ten fields. The first topic is Blind dates with books.'],
      ['Try No candidates, Partial, Stale and Unavailable. Then try Quiet.','The first four are incomparable and show no difference badges. Only the complete quiet fixture reports two empty charts.'],
      ['In the reader, compare the publication time and SHA-256 for Current, Partial and Stale.','All three retain the same time and digest. An impaired chart offers no new decisions. Unavailable shows no chart.']
    ]},
  {title:'Review · preserve decisions across revisions',head:acceptance,ids:['16.1','05.1'],
    status:'Branch check · use a fresh local browser profile and sample notes. Export before testing a restore.',
    link:'/features#05.1',label:'Open feature 05.1',
    steps:[
      ['Open /features#05.1 directly, reload, then select First scope under Review order.','Feature acceptance remains visible. Filtering shows 22 features and 126 tasks. Original order restores all 90 features and 544 tasks.'],
      ['In a disposable profile, deny a sample item with a note, reopen it and export a backup. Restore that backup after a second change.','The note survives reopening. Restored decisions and the previous history are both accessible.'],
      ['Run node --test v2/features.test.mjs. Check the changed-version and conflict examples.','Only the changed criterion reopens. Its prior note is archived. Incompatible history is rejected before import.']
    ]},
  {title:'Scanner · distinguish attempts from publication',head:baseline,ids:['16.1','16.2','05.3'],
    status:'Original branch check · initially unverified locally. See the later offline runner results below.',
    link:repo+'/blob/'+baseline+'/docs/v2/edition-baseline.md',label:'Open baseline checks',
    steps:[
      ['In an isolated checkout with cached modules run GOPROXY=off GOTOOLCHAIN=local go test -mod=readonly -count=1 -run "^TestEditionBaseline$" -v ./internal/scanner','The named test must run. The first attempt publishes one row. A successful empty shortlist leaves the row and publication time alone.'],
      ['Review the cached and cancelled cases in the test.','A cached batch can be published again without advancing its poll or event time. Cancellation cannot advance the chart. A missing compiler is unverified.']
    ]},
  {title:'Sources · review coverage and clocks',head:baseline,ids:['02.1','02.2','03.1','18.1'],
    status:'Branch check · 72 inventory entries and templates. No live availability or rights verified.',
    link:repo+'/blob/'+baseline+'/docs/v2/source-ledger.md',label:'Open source ledger',
    steps:[
      ['Run node --test scripts/source-ledger.test.mjs in the pinned scanner branch.','All seven offline checks pass. Thirty fictional records retain stable identity and separate clocks.'],
      ['Read the five cultural examples and inspect the rights tests.','Audio and image matching remain uncovered. No fixture permission unlocks a real source.']
    ]},
  {title:'Brief · rehearse a brand decision',head:study,ids:['01.1','01.3','01.4','05.1','10.1'],
    status:'Fictional rehearsal only. Participant testing, customer contact and sales remain unverified.',
    link:repo+'/blob/'+study+'/docs/v2-reader-study.md',label:'Open rehearsal instructions',
    steps:[
      ['Open the reader under Current and expand Practice a morning brief. Switch from Bookshop to Walking club and open the suggested source.','The recommended topic changes to the colour walk. The source opens in the original chart and public order is unchanged.'],
      ['Choose Earlier, then run node --test tests/v2/decision-evidence.test.mjs in the pinned checkout.','The later brief is hidden. Missing observations stay unknown. Only confirmed assisted pitches count and analyst purchases cannot qualify software demand.']
    ]},
  {title:'V2 · Chart comparison',head:preview,ids:['04.1','05.3'],status:'Direct branch work · synthetic display checks only',
    link:'/compare',label:'Open comparison',
    steps:[
      ['Choose Mock and Rank swap. Expand the first position.','Two positions differ. The expanded row shows the two topics and changed fields.'],
      ['Switch to Same fields, then Score change.','The first reports matching published fields. The second highlights one score change.'],
      ['Select Mixed scans, Stale and Incomplete in turn.','Each says Incomparable and suppresses difference badges. Live stays off.']
    ]},
  {title:'Offline · Blinded near misses',head:diagnostic,ids:['17.3','04.1'],status:'Direct branch work · rehearsal only. No representative scans.',
    link:repo+'/blob/'+diagnostic+'/scripts/near-miss.md',label:'Read the protocol',
    steps:[
      ['In an isolated checkout at this revision, run node --test scripts/near-miss.test.mjs with Node 24.','Five tests pass with no skips. No collection or service is required.'],
      ['Follow the protocol to print only the cards. Check the keys and repeat with a fresh session.','Seven cards have only id and summary. IDs change. No score, cohort or publication hints appear.'],
      ['Use the all-unsure example and then try submitting again.','Four unresolved pairs, zero decisive pairs. The second join fails. This does not satisfy the full pilot criterion.']
    ]},
  {title:'#54 · Atlas safety and recovery',pr:54,head:'813d8b4e099d8c17c374df250993d3104f282580',ids:['16.5','16.1'],status:draft,
    steps:[
      ['Read Files changed and Checks. Compare the PR head to the pinned commit below.','A different head requires a new review. The policy and rollback instructions are both present.'],
      ['In a disposable offline checkout at the pinned head, inspect the fixture script, then run npm run test:atlas-policy.','Exit 0. Additive plans pass. Destructive changes and new uniqueness on existing tables are rejected.'],
      ['Read docs/recovery.md. Do not apply a schema or start a machine.','The procedure separates local recovery from proof of real account recovery. Production recovery remains unverified.']
    ]},
  {title:'#55 · Cloudflare edge policy',pr:55,head:'5430a1b72e68f5fcbab9c4ae7f8e069467d06393',ids:['18.4','16.4'],status:draft,
    steps:[
      ['Compare Files changed and Checks with the pinned head. Inspect the edge policy and its test script.','Review is tied to this exact revision. Different revisions need another review.'],
      ['In a disposable offline checkout at this head, run npm run test:edge.','Exit 0. The route classes, allowed origins, forwarded headers and security headers pass their fixtures.'],
      ['Inspect the throttled response in the diff without sending traffic.','HTTP 429 has Retry-After 60 and no-store. This does not prove production enforcement or cache isolation.']
    ]},
  {title:'Offline · Scanner parity',head:diagnostic,ids:['04.1'],status:'Original local reproduction steps · subsequently verified on the offline runner.',
    steps:[
      ['Use Go 1.27.5, cached modules and Node 24 in an isolated checkout. Run GOPROXY=off GOTOOLCHAIN=local go test -mod=readonly -count=1 -v -run "^(TestCaptureProbe|TestSelectionDiagnosticParity)" ./internal/scanner','Three capture tests and one selection parity test must execute. Missing tools or dependencies leave this unverified.'],
      ['Run RUN_SCANNER_FIXTURE=1 node --test scripts/peep-adapter.test.mjs scripts/selection-diagnostic.test.mjs','No skips. Both bridge checks pass and serialized charts match.']
    ]},
  {title:'Preview · Billboard comprehension',head:preview,ids:['05.1'],status:'User test needed · no PR',link:'/',label:'Open Billboard',
    steps:[
      ['In an approved session, give five first-time target creators the Billboard separately. Start a timer at page load.','Each sees the fictional edition without prompting.'],
      ['Ask each to explain one change and locate its supporting source. Record time and errors.','At least four of five do both within 60 seconds unaided. A solo walkthrough is practice only.']
    ]},
  {title:'Recovery · inspect a missing source window',head:recovery,ids:['02.3','05.3','16.2'],
    status:'Fictional replay. The restart model runs in memory. Production recovery remains unverified.',
    link:'/#reader',label:'Open reader',
    steps:[
      ['Choose Earlier and note the time. Try Scheduled pause, Timeout and Rate limit.','The chart stays at 08:00 UTC. Each example identifies the source and missing interval. A pause leaves the attempt time unchanged.'],
      ['Try Invalid response, Empty response and Stale response.','Each says Coverage gap. No change percentage, brief or pitch controls appear. An empty response leaves audience activity unknown.'],
      ['Select Show recovery at 09:00 UTC. Then try Empty response under Edition replay on /compare.','Six topics and decisions return on recovery. The impaired comparison says Incomparable.'],
      ['Run node --test v2/edition.test.mjs at this revision.','A writer interrupted by a restart cannot publish. The last committed digest survives and a new writer can publish once.']
    ]},
  {title:'Evidence · count originals and keep unknowns',head:audit,ids:['03.2','17.1'],
    status:'Fictional records and register totals only. Go fingerprint parity and row-level journal review are open.',
    link:repo+'/blob/'+audit+'/docs/v2/independence.md',label:'Read counting rules',
    steps:[
      ['Run node --test scripts/independence.test.mjs at the pinned revision.','Eight checks pass. One original with 100 copies has 101 citations. An unknown contributing actor leaves the participant total unknown.'],
      ['Run node --test scripts/discovery-audit.test.mjs and read docs/v2/discovery-audit.md.','Six checks pass. The December 13 register has 40 reported absences and five unknowns. Conditional recall and source coverage remain undefined.']
    ]},
  {title:'Scanner · verify the offline runner results',head:audit,ids:['04.1','16.1','16.2'],
    status:'Offline run passed on Go 1.27.5 and Node 24.22.3. No live benchmark or pilot.',
    link:repo+'/actions/runs/49452864267',label:'Inspect test run',
    steps:[
      ['Open the scanner job and expand the fixture step. Check the baseline and diagnostic revisions.','The two revisions begin 16ca50e and d03ec14. Five top-level Go tests pass, including selection parity and capture probe tests.'],
      ['Find the two Node test summaries and both scanner bridge checks.','21 baseline and 77 diagnostic checks pass. Both suites have zero skips. The bridges repeat scanner fixtures.']
    ]},
  {title:'Reader · test all 20 topics and citations',head:fullChart,ids:['05.2','06.1','08.1'],
    status:'Fictional notes only. This checks navigation and source alignment. Human comprehension remains open.',
    link:'/#reader/top-20',label:'Open 20 topics',
    steps:[
      ['Open the bakery story and select the record club citation.','The supporting note is the second one, dated 08:42 UTC. The notes cannot establish attendance.'],
      ['Go back. Search for pocket kites. Use Enter on the source link, choose Watch and go back again.','The one result keeps rank 20. Growth is unknown because the previous hour was zero. Focus, search and Watch return with you.'],
      ['Clear search. Select Three examples, then Twenty topics.','You see three rows followed by twenty. Each reason has a source. A fresh tab can open a topic link without the decision.'],
      ['Open Compare charts, choose Edition replay and Twenty topics. Expand the final row.','All 20 positions match across the ten published fields. The last item is the pocket kite example.']
    ]}
].map(r=>({...r,key:(r.pr||r.ids.join('-'))+'-'+r.head,url:repo+'/commit/'+r.head,prUrl:r.pr?repo+'/pull/'+r.pr:null}))
