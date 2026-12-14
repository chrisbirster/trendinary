// Add new revisions as new records. Never reuse a key for a different head.
const repo='https://github.com/chrisbirster/trendinary'
const diagnostic='d03ec144de1df69211ec31748e72db1b55df9a95'
const preview='10380dac2414ae918ddb3d4c5e1e038be90fd4f2'
const draft='Draft targeting dev · conflicts reported · CI and Branch flow failed. Recheck GitHub before sign-off.'
export const reviews=[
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
  {title:'Offline · Scanner parity',head:diagnostic,ids:['04.1'],status:'Local Go verification needed · no PR',
    steps:[
      ['Use Go 1.27.5, cached modules and Node 24 in an isolated checkout. Run GOPROXY=off GOTOOLCHAIN=local go test -mod=readonly -count=1 -v -run "^(TestCaptureProbe|TestSelectionDiagnosticParity)" ./internal/scanner','Three capture tests and one selection parity test must execute. Missing tools or dependencies leave this unverified.'],
      ['Run RUN_SCANNER_FIXTURE=1 node --test scripts/peep-adapter.test.mjs scripts/selection-diagnostic.test.mjs','No skips. Both bridge checks pass and serialized charts match.']
    ]},
  {title:'Preview · Billboard comprehension',head:preview,ids:['05.1'],status:'User test needed · no PR',link:'/',label:'Open Billboard',
    steps:[
      ['In an approved session, give five first-time target creators the Billboard separately. Start a timer at page load.','Each sees the fictional edition without prompting.'],
      ['Ask each to explain one change and locate its supporting source. Record time and errors.','At least four of five do both within 60 seconds unaided. A solo walkthrough is practice only.']
    ]}
].map(r=>({...r,key:(r.pr||r.ids.join('-'))+'-'+r.head,url:repo+'/commit/'+r.head,prUrl:r.pr?repo+'/pull/'+r.pr:null}))
