"""Writes build/guide.html. Stops if a code excerpt no longer matches the repository."""
import re,sys,pathlib,json
from fig import *
HERE=pathlib.Path(__file__).resolve().parent
R=HERE.parents[1]
OUT=HERE/'build'
pages=json.loads((OUT/'pages.json').read_text()) if (OUT/'pages.json').exists() else {}
def I(s): return re.sub(r'`([^`]+)`',lambda m:f'<code>{e(m[1])}</code>',re.sub(r'\*\*(.+?)\*\*',r'<b>\1</b>',s))
def P(*s): return ''.join(f'<p>{I(x)}</p>' for x in s)
def UL(*s,t='ul'): return f'<{t}>'+''.join(f'<li>{I(x)}</li>' for x in s)+f'</{t}>'
def code(src,f,note=''):
    src=src.strip('\n')
    if f:
        have={l.strip() for l in open(R/f)}
        for l in src.split('\n'):
            if l.strip() and l.strip()!='...' and l.strip() not in have: sys.exit(f'NOT IN {f}: {l}')
    def hl(l):
        m=re.search(r'(//|--).*$',l); c=''
        if m: c=f'<i>{e(m[0])}</i>'; l=l[:m.start()]
        l=e(l,quote=False)
        l=re.sub(r'\b(func|return|if|err != nil|type|interface|struct|var|switch|case|default|UPDATE|SET|WHERE|AND)\b',r'<b>\1</b>',l) if f else l
        return l+c
    cap=f'<div class="src">{e(f)}{" · "+e(note) if note else ""}</div>' if f else ''
    return f'<div class="code">{cap}<pre>'+'\n'.join(hl(l) for l in src.replace('\t','  ').split('\n'))+'</pre></div>'
fn=[0]
def FIG(s,cap): fn[0]+=1; return f'<figure>{s}<figcaption><b>Figure {fn[0]}.</b> {I(cap)}</figcaption></figure>'
def T(head,rows,cls='',widths=()):
    cg='<colgroup>'+''.join(f'<col style="width:{w}%">' for w in widths)+'</colgroup>' if widths else ''
    return f'<table class="{cls}">{cg}<thead><tr>'+''.join(f'<th>{I(h)}</th>' for h in head)+'</tr></thead><tbody>'+''.join('<tr>'+''.join(f'<td>{c[1:] if c.startswith("^") else I(c)}</td>' for c in r)+'</tr>' for r in rows)+'</tbody></table>'
def chip(t,l): bg,fg=C[l]; return f'<span class="chip" style="background:{bg};color:{fg}">{e(t)}</span>'
def mark(t,solid): return f'<span class="chip {"solid" if solid else "open"}">{e(t)}</span>'
def BREAK(do,see,db=False): return f'<aside><h3>Break it</h3><p>{I(do)}</p><p><b>You should see:</b> {I(see)}</p>'+('<p class="db">Needs Postgres: use <code>make test-postgres</code>.</p>' if db else '')+'</aside>'
qs=[]
def Q(q,a): qs.append((q,a)); return f'<p class="q"><b>Question {len(qs)}.</b> {I(q)}</p>'
chs=[]
def CH(title,*body):
    n=len(chs)+1; chs.append(title); return f'<section class="ch" id="c{n}"><h1>{n}. {e(title)}</h1>'+''.join(body)+'</section>'
B=[]
# ---------- 1
nest=box(8,8,644,268,'cmd/server','cmd','builds every part and connects them',top=True)
nest+=box(28,62,154,196,'controller','controller',('HTTP in and out','','parse, validate,','status codes'))
nest+=box(248,62,164,196,'usecase','usecase',('steps and transaction',),top=True)
nest+=box(266,128,128,112,'domain','domain',('business rules','no I/O, no clock'))
nest+=box(478,62,154,196,'adapter','adapter',('Postgres, memory, mail','','turns rows and','failures into','domain types'))
nest+=line(184,160,246,160)+text(215,152,'imports',11.5)+line(476,160,414,160)+text(445,152,'imports',11.5)
B.append(CH('The idea in one picture',
P('Business rules change for different reasons than databases and web APIs do. When they share the same functions, changing one risks breaking the other, and testing a rule needs a database. Clean architecture separates them with one rule: **imports point inwards**. The rules in the middle know nothing about HTTP or SQL.'),
FIG(svg(660,284,nest,'Nested layers with imports pointing inwards to the domain'),'The four layers and the program that connects them. Every arrow is an import, and none points outwards. The colours mean the same layer in every figure of this guide.'),
T(['Layer','Its job','It must not'],[
['^'+chip('domain','domain'),'Decide what is allowed','Do I/O, or ask what time it is'],
['^'+chip('usecase','usecase'),'Run one user goal: load, ask the domain, save','Hold rules, or know about SQL and status codes'],
['^'+chip('adapter','adapter'),'Talk to a database or a mail system','Decide business rules'],
['^'+chip('controller','controller'),'Turn HTTP into calls, and results into HTTP','Start transactions'],
['^'+chip('cmd','cmd'),'Build the adapters and connect the layers','Contain logic that needs its own rules']],widths=(17,43,40)),
'<h2>The example you will follow</h2>',
P('A user registers with a name and an email address. The server mails them a token, and they have five minutes to send it back. That is small, but it raises real questions: what if two people register the same address at once, and what if the server dies before it sends the mail?'),
Q('A colleague wants `user.go` to read the clock with `time.Now()`. Which rule does that break, and what would become harder?','The domain does not read the clock. The five-minute limit could then only be tested by waiting or by changing the limit. The use case passes the time in: `user.ConfirmEmail(a.now())`.')))
# ---------- 2
g=box(8,8,644,34,'cmd/server','cmd')
g+=box(8,90,118,42,'controller','controller')+box(212,90,136,42,'adapter/memory','adapter')+box(368,90,142,42,'adapter/postgres','adapter')+box(536,90,116,42,'adapter/mail','adapter')
g+=box(60,208,180,42,'usecase/accounts','usecase')+box(420,208,186,42,'usecase/notifications','usecase')
g+=box(60,300,180,42,'domain/accounts','domain')+box(420,300,186,42,'domain/notifications','domain')
g+=box(240,392,180,42,'domain','domain','error kinds, Secret')
g+=line(330,44,330,86)+text(338,69,'imports everything below',11.5,anchor='start')
g+=line(70,134,110,204)+line(258,134,170,204)+line(306,134,470,204)+line(410,134,220,204)+line(450,134,505,204)+line(594,134,555,204)
g+=line(150,252,150,296)+line(513,252,513,296)+line(170,344,280,388)+line(493,344,380,388)
g+=line(246,229,414,229,'r',True,False)+cross(330,229)+text(330,254,'no imports between features',11.5,RED)
g+=line(246,321,414,321,'r',True,False)+cross(330,321)
B.append(CH('Packages are the boundary',
P('Go has no keyword for a layer. A package is the tool: the compiler already controls what crosses it. This example has two features, Accounts and Notifications, and each gets its own domain and use case package.'),
FIG(svg(660,440,g,'Import graph of the packages'),'Which package imports which. Adapters serve both features. The features never import each other. Outer packages may also import the domain directly, which is left out here.'),
P('The compiler refuses import cycles, but it would accept a use case that imports a database driver. So a test holds a list of what each package may import, and fails for anything else. A new package fails too, until you decide where it belongs.'),
code('''var allowed = map[string][]string{
	"domain":                {},
	"domain/accounts":       {"domain"},
	...
	"usecase/accounts":      {"domain", "domain/accounts"},''','internal/dependency_test.go','shortened'),
BREAK('In `internal/usecase/accounts/account.go`, copy the import of `internal/domain/accounts`, put `_` in front of it and change `accounts` to `notifications`. Run `make test`.','`TestDependencyRule` fails with "usecase/accounts must not import …/domain/notifications".'),
Q('Two files in one package: `rules.go` and `sql.go`. Are they two layers?','No. Files in one package see everything in each other, so nothing stops a rule from using SQL. The boundary is the package.')))
# ---------- 3
lanes=[(44,'Client','','ext',76),(180,'controller','','controller',104),(330,'usecase','accounts','usecase',104),(474,'domain','accounts','domain',104),(606,'adapter','storage','adapter',96)]
s3=seq(lanes,[('msg',0,1,'POST /users'),('self',1,'name and email present?'),('msg',1,2,'Register(name, email)'),('msg',2,3,'NewUser(id, …)'),('self',3,'rules + UserRegistered'),('msg',3,2,'user',1),('open',2,4,'one transaction'),('msg',2,4,'CreateUser(user)'),('msg',2,4,'AppendEvents(UserRegistered)'),('close',),('msg',2,1,'user ID',1),('msg',1,0,'201 + ID',1)],'Sequence of a registration')
B.append(CH('Follow one request',
P('Read the code in the order that a request travels. Each layer does one kind of work and hands over.'),
FIG(s3,'Registering a user. Solid arrows are calls, dashed arrows are results. The user and the event are saved together or not at all. No mail is sent yet: chapter 7 explains why.'),
code('''func (a *Account) Register(ctx context.Context, name string, email accounts.Email) (accounts.UserID, error) {
	id := accounts.UserID(rand.Text())
	user, err := accounts.NewUser(id, name, email)
	if err != nil {
		return "", err
	}
	// Take the events once, outside the callback: a second run would find none.
	events := user.TakeEvents()

	err = a.inTx(ctx, func(ctx context.Context, store AccountStore) error {
		if err := store.CreateUser(ctx, user); err != nil {
			return err
		}
		return store.AppendEvents(ctx, events...)
	})
	...
}''','internal/usecase/accounts/account.go','shortened'),
P('Notice what is missing: no SQL, no JSON, no status code and no rule about names. The use case only knows the order of the steps.'),
Q('Why does the controller check that the email is present, if the domain checks the email too?','They answer different questions. The controller asks if the request is complete, and can name every missing field (400). The domain asks if the value is allowed (422), and must check on its own, because a command-line tool could call it without the controller.')))
# ---------- 4
st=box(8,92,146,64,'Registered','domain','no token yet',mono=False,size=13)+box(258,92,146,64,'Token issued','domain','hash and time stored',mono=False,size=13)+box(506,92,146,64,'Confirmed','domain','token hash cleared',mono=False,size=13)
st+=line(156,124,255,124)+text(205,115,'IssueToken',11.5,mono=False)+line(406,124,503,124)+text(454,107,'ConfirmEmail',11.5)+text(454,143,'within 5 min',11.5,GREEN,weight=600)
st+=path('M300 90C300 48 362 48 362 88')+text(331,42,'IssueToken again: new hash, new 5 minutes',11.5)
st+=path('M362 158C362 200 300 200 300 160','r')+text(331,206,'ConfirmEmail too late: ErrTokenExpired, nothing changes',11.5,RED)
st+=path('M548 90C548 48 610 48 610 88','r')+text(579,42,'IssueToken: refused',11.5,RED)
B.append(CH('Rules live in the domain',
P('A `User` protects its own rules. Its fields are unexported, so other packages can only change it through methods named after what happens. There is no `SetConfirmed`.'),
FIG(svg(660,182,'<g transform="translate(0 -30)">'+st+'</g>','States of a user'),'The life of a user. Red arrows are attempts that the domain refuses.'),
code('''// ConfirmEmail confirms the email if the token was issued within ConfirmWithin.
func (u *User) ConfirmEmail(now time.Time) error {
	if now.Sub(u.state.TokenIssuedAt) > ConfirmWithin {
		return ErrTokenExpired
	}
	u.state.ConfirmedAt = now
	u.state.TokenHash = ""
	u.state.TokenIssuedAt = time.Time{}
	u.events = append(u.events, EmailConfirmed{UserID: u.state.ID})
	return nil
}''','internal/domain/accounts/user.go'),
UL('**The time is an argument.** A test can check exactly five minutes without waiting.',
'**The limit is a constant.** Tests move the clock, not the rule.',
'**The method records an event.** The use case saves it with the user.'),
'<h2>Where does a rule belong?</h2>',
T(['The rule needs','Put it in','Example here'],[['One value','A value type','`Email.Validate`'],["One entity's state",'A method on the entity','`User.ConfirmEmail`'],['Data only the database knows','A constraint, reported as a domain error','An email is used once']],widths=(32,38,30)),
BREAK('In `ConfirmEmail`, change `>` to `>=`. Run `make test`.','`TestConfirmEmail/at_the_limit` fails. One character in a rule, caught in milliseconds without a database.')))
# ---------- 5
def dep(x,bad):
    o=''
    if bad:
        o+=box(x,40,280,70,'usecase/accounts','usecase','calls postgres.DB directly')+box(x,196,280,58,'adapter/postgres','adapter')
        o+=line(x+140,112,x+140,193,'r')+text(x+150,157,'imports and calls',11.5,RED,'start')
    else:
        o+=box(x,40,280,70,'usecase/accounts','usecase',('declares interface AccountStore',))+box(x,196,280,58,'adapter/postgres','adapter','Tx has the methods it asks for')
        o+=line(x+90,193,x+90,113)+text(x+80,157,'imports',11.5,INK,'end')+line(x+170,112,x+170,193,'k',True)+text(x+180,157,'calls at run time',11.5,INK,'start')
    return o
d=text(148,22,'Without an interface',13,RED,weight=600)+text(512,22,'With an interface',13,GREEN,weight=600)+dep(8,1)+dep(372,0)
B.append(CH('The caller declares the interface',
P('The use case needs storage, but it must not import Postgres. The answer is to turn the import around: the use case says what it needs, and the adapter fits itself to that.'),
FIG(svg(660,262,d,'Import direction with and without an interface'),'On the right, calls still go from the use case to Postgres while the program runs. Only the import points the other way, so the use case compiles and runs in tests without Postgres.'),
code('''type AccountStore interface {
	// CreateUser returns accounts.ErrEmailTaken when the email is in use.
	CreateUser(context.Context, *accounts.User) error
	// UserByID returns accounts.ErrUserNotFound when no user has the ID.
	UserByID(context.Context, accounts.UserID) (*accounts.User, error)
	...
}''','internal/usecase/accounts/account.go','shortened'),
P('In Go, a type satisfies an interface by having its methods. The adapter needs no `implements` keyword, but it can ask the compiler to check:'),
code('''	_ accountsuc.AccountStore = (*Tx)(nil)''','internal/adapter/postgres/postgres.go','in a var block'),
P('The comments matter as much as the methods. They say which domain error each method returns, and that is part of the contract.'),
'<h2>Does it really make storage replaceable?</h2>',
P('The example has two storage adapters, in memory and Postgres, and both pass the same tests. But adding Postgres showed that the old contract was too loose. Two duties had to be written down: return every error that the store returns, and only update a user that you loaded or created in the same transaction. **An interface with one implementation is a guess. The second one tests it.**'),
Q('Why is `AccountStore` declared in `usecase/accounts`, and not in a shared `ports` package or next to the Postgres code?','The caller knows what it needs, so the interface stays small. Next to the Postgres code, the use case would have to import the adapter. A shared package collects methods that no single caller needs.')))
# ---------- 6
ln=[(110,'Request A','','usecase',110),(330,'users row','in Postgres','adapter',110),(550,'Request B','','usecase',110)]
v=seq(ln,[('msg',0,1,'load: version 2'),('msg',2,1,'load: version 2'),('msg',0,1,'UPDATE … version = 2'),('self',1,'1 row changed, now version 3'),('self',0,'commit: 200'),('msg',2,1,'UPDATE … version = 2'),('self',1,'0 rows changed'),('self',2,'roll back, wait 10–50 ms',),('msg',2,1,'run again: find token'),('self',1,'no such token any more'),('self',2,'ErrUserNotFound: 404')],'Two requests confirm the same token',step=27)
B.append(CH('Two requests at the same time',
P('Two requests send the same token at once. Both load the user, both see "not confirmed", and both save. Without protection, both succeed and the second save overwrites the first. This is a **lost update**.'),
FIG(v,'The version check stops the second save. Request B runs again on fresh data and gets the right answer: the token has been used.'),
P('Each row has a version. An update only works if the version is still the one that was loaded:'),
code('''		UPDATE users
		SET name = $3, email = $4, token_hash = $5, token_issued_at = $6, confirmed_at = $7, version = version + 1
		WHERE id = $1 AND version = $2`,''','internal/adapter/postgres/accounts.go'),
P('The version never leaves the adapter. The use case only knows that its callback **may run more than once**. So the callback loads the user itself, and never sends mail or calls another system. After five failed runs, the adapter gives up with an error.'),
'<h2>Let the database decide what is unique</h2>',
P('Checking whether an email is free and then inserting leaves a gap between the two steps. Another request can use it. So the Postgres adapter just inserts, and translates the violation into `ErrEmailTaken`. In a test, 20 requests register one address at once: 1 succeeds and 19 are told that it is taken.'),
BREAK('In `UpdateUser` in `internal/adapter/postgres/accounts.go`, replace `return errConflict` with `return nil`.','`TestConcurrentConfirmSameToken` fails, because both requests now succeed. `TestInTxRunsAgainOnVersionConflict` and `TestInTxGivesUp` fail too.',True)))
# ---------- 7
def row(y,title,parts,res,good):
    o=text(8,y,title,12.5,INK,'start',600); x=8
    for t,l,w in parts:
        if l=='x': o+=cross(x+w/2-4,y+31,8)+text(x+w/2-4,y+61,t,11,RED); x+=w
        else: o+=box(x,y+13,w,36,t,l,mono=False,size=11.5); x+=w+8
    return o+text(652,y+35,res,12,GREEN if good else RED,'end',600)
o7=row(18,'Send inside the transaction',[('save user','adapter',84),('send mail','adapter',84),('commit fails','x',70)],'Mail for a user who does not exist',0)
o7+=row(104,'Send after the transaction',[('save user','adapter',84),('commit','adapter',70),('killed','x',38),('send mail','ext',84)],'User exists, mail never sent',0)
o7+=row(190,'Save an event, send later (outbox)',[('save user','adapter',84),('save event','adapter',84),('commit','adapter',70),('killed','x',38),('send mail','adapter',84)],'Mail sent after restart',1)
B.append(CH('Never lose an event: the outbox',
P('Saving a user and sending a mail are two systems, and no transaction covers both. Whichever comes first, a failure in between leaves them out of step.'),
FIG(svg(660,256,o7,'Three ways to send a mail and what a failure does'),'Three orders, and what a failure does to each. Only the outbox keeps a record that the mail is still owed.'),
P('The outbox is a table next to the users table. The event is written in the same transaction as the user, so both exist or neither does. A loop called the **relay** reads the oldest event every second, delivers it, and deletes it only after that worked.'),
code('''		if err := handle(ctx, id, event); err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx, `DELETE FROM outbox WHERE id = $1`, id); err != nil {''','internal/adapter/postgres/outbox.go','inside the loop of Relay'),
UL('**The price is repetition.** If the server stops after delivering and before deleting, the event is delivered again. This is called **at least once**, and chapter 8 deals with it.',
'**Order has a price too.** The relay stops at the first failure, so one event that keeps failing holds up all later mail. The log names it, and `docs/operations.md` explains how to clear it.',
'**One relay at a time.** With several servers, a lock in Postgres makes sure that only one delivers.'),
Q('With the in-memory adapter, does the outbox still protect against a crash?','No. The outbox is only as durable as where it is stored. In memory, the users and the events disappear together. That is consistent, but nothing survives.')))
# ---------- 8
l8=[(54,'relay','adapter','adapter',84),(186,'cmd/server','','cmd',100),(336,'usecase','notifications','usecase',112),(484,'usecase','accounts','usecase',104),(610,'adapter','mail','adapter',84)]
s8=seq(l8,[('msg',0,1,'event 1'),('msg',1,2,'SendConfirmation'),('self',2,'1. result for event 1? No'),('msg',2,3,'2. issue()'),('self',3,'store hash of new token'),('msg',3,2,'address, raw token',1),('msg',2,4,'3. send the mail'),('msg',4,2,'accepted',1),('self',2,'4. store result: sent'),('msg',2,1,'done',1),('msg',1,0,'done',1),('self',0,'delete event 1')],'Delivery of UserRegistered to Notifications',step=26)
B.append(CH('Two features, one event',
P('Accounts knows when a user registers. Notifications knows how to send a mail once. Neither imports the other, so `cmd/server` connects them: it takes the event from the relay and calls Notifications.'),
FIG(s8,'One delivery. `issue` is a function that `cmd/server` passes in, so Notifications can get a token without knowing that Accounts exists.'),
'<h2>Why look for a result first?</h2>',
P('Steps 1 and 2 cannot be swapped. A new token replaces the old one. If the event arrives twice and a token is created first, the token already in the inbox stops working, and the second mail is never sent.'),
code('''	if _, found, err := n.store.FindNotification(ctx, id); err != nil || found {
		return err
	}

	msg, needed, err := issue(ctx)''','internal/usecase/notifications/notification.go'),
'<h2>Why is the token not in the event?</h2>',
P('Then the raw token would be stored in the outbox, where anyone who can read the database could use it. Instead the token is created just before the mail is sent, and only its SHA-256 hash is stored. The type `domain.Secret` prints as `[REDACTED]`, so it cannot reach a log by accident.'),
BREAK('In `SendConfirmation`, move the `issue` block above the `FindNotification` block. Run `make test`.','`TestTokenWorksAfterRedelivery` fails: the user has a mail with a token that no longer works. Several tests in `usecase/notifications` fail too.')))
# ---------- 9
k=''; xs=[8,140,272,404,536]; names=[('Save user','and event'),('Store hash','of new token'),('Send','the mail'),('Store','the result'),('Delete','the event')]
for x,(a,b),l in zip(xs,names,['adapter']*5): k+=box(x,14,112,44,a,l,b,mono=False,size=12)
for x in xs[1:]: k+=line(x-19,36,x-3,36)
outs=[(42,['Nothing was','saved. The','client gets','no success.'],1),(130,['Delivered after','the restart.','One mail.'],1),(262,['A new token','replaces the','old hash.','One mail.'],1),(394,['A second mail.','Only the newest','token works.'],0),(526,['Result found.','No second mail.'],1)]
for x,t,ok in outs:
    k+=f'<line x1="{x}" y1="{62}" x2="{x}" y2="96" stroke="{RED}" stroke-width="1.4" stroke-dasharray="4 3"/>'+cross(x,104,6)
    for i,z in enumerate(t): k+=text(x,130+i*16,z,11.5,GREEN if ok else RED,weight=600 if i==0 else 400)
B.append(CH('What if the server dies here?',
P('A good way to judge a design is to stop it at every step and ask what is left. With Postgres, this example has five places to look at.'),
FIG(svg(660,186,k,'Outcome of a crash at each step'),'A red cross marks where the server is killed, and the text says what happens after a restart. The first cross is during the first save, the others are between two steps.'),
P('No case loses the mail. One case sends it twice, and **no design can avoid that**: the mail system and the database cannot commit together. The choice is between "maybe twice" and "maybe never", and for a confirmation mail, twice is better.'),
T(['Killed','How the example tests it'],[
['Before the event is delivered','`TestEventSurvivesKill` starts a real server, kills it with SIGKILL, restarts it and confirms with the token from the mail'],
['After sending, before the result is stored','`TestSecondMailWhenResultIsLost` simulates it'],
['After the result, before the delete','`TestRedeliverySendsOneMail` delivers one event twice'],
['During the first save, or before the mail is sent','Not tested with a kill. A transaction that fails is tested to store nothing']],widths=(36,64)),
'<h2>See it yourself</h2>',
code('''make db                                                                   # terminal 1
export DATABASE_URL='<the URL it printed>'                                # terminal 2
make run                                                                  # terminal 2
curl localhost:8080/users -d '{"name":"Ann","email":"ann@example.com"}'   # terminal 3''',None),
P('`make db` starts Postgres in Docker and prints the URL. Stop the server with Ctrl+C and start it again: `curl localhost:8080/users` still lists Ann. Now run `unset DATABASE_URL` and do the same: after the restart, the list is empty.'),
Q('Would it help to store the result before sending the mail?','It would turn "maybe twice" into "maybe never". If the server died between the two steps, the result would say `sent`, and nobody would send the mail.')))
# ---------- 10
c=''; X=[8,142,276,410,544]; W=108
def er(y,t):
    o=''
    for i,(x,(a,l,s)) in enumerate(zip(X,t)):
        o+=box(x,y,W,62,a,l,s,mono=False,size=11.5)
        if i<4: o+=line(x+W+2,y+31,x+W+23,y+31)
    return o
c=''.join(text(x+W/2,16,h,11.5,MUTE,weight=600) for x,h in zip(X,['Postgres','adapter','use case','controller','client']))
c+=er(26,[('Violation','ext',('users_email_key',)),('ErrEmailTaken','adapter',('kind: conflict',)),('Passes it on','usecase',('unchanged',)),('Kind: conflict','controller',('becomes 409',)),('409','ext',('conflict: email','is taken'))])
c+=er(108,[('Cannot connect','ext',()),('Adds context','adapter',('no domain kind',)),('Passes it on','usecase',('unchanged',)),('Unknown','controller',('logs the details',)),('500','ext',('internal error',))])
B.append(CH('Errors speak the language of the domain',
P('The use case should not know what `23505` means, and the client should not see SQL. So each error is translated once, at the edge where it enters.'),
FIG(svg(660,178,c,'Two errors on their way from Postgres to the client'),'An expected failure becomes a domain error with a kind. Anything else stays unknown, is logged, and tells the client nothing.'),
P('There are only four **kinds**, and every specific error wraps one. The controller looks at the kind, so a new error needs no change there.'),
T(['Kind','Example','Status'],[['`ErrInvalid`','`ErrEmailFormat`: email is malformed','422'],['`ErrNotFound`','`ErrUserNotFound`: no user has this token','404'],['`ErrConflict`','`ErrEmailTaken`: email is taken','409'],['`ErrExpired`','`ErrTokenExpired`: older than five minutes','410'],['none','Lost connection, or a bug','500']],widths=(22,60,18)),
code('''	ErrEmailTaken       = fmt.Errorf("%w: email is taken", domain.ErrConflict)''','internal/domain/accounts/errors.go'),
'<h2>Build it: a limit on names</h2>',
P('Reject names longer than 100 characters. Try it before you read on.'),
UL('In `errors.go`, add `ErrNameLength`, which wraps `domain.ErrInvalid`.','In `NewUser`, append it to `errs` when `utf8.RuneCountInString(name) > 100`. Add a case to the domain tests.','Run the server and register a user with 101 letters.',t='ol'),
P('The API answers 422 with "invalid: name is longer than 100 characters". You changed two files in the domain, and nothing in the use case, the adapters or the controller. That is what the layers are for.')))
# ---------- 11
pg=''
def cells(x,y,names,hi=(),new=()):
    o=''
    for i,n in enumerate(names):
        f,s=('#FFFFFF','#8FA3BA')
        if n in hi: f,s=C['bad']
        if n in new: f,s=C['domain']
        o+=f'<rect x="{x+i*58}" y="{y}" width="52" height="28" rx="4" fill="{f}" stroke="{s}"/>'+text(x+i*58+26,y+18.5,n,12)
    return o
pg+=text(8,30,'Page 1',12.5,INK,'start',600)+cells(150,12,['Bea','Cem','Dan'])+text(334,30,'Then Abe registers and sorts first.',12,MUTE,'start')
pg+=text(8,84,'Page 2 by offset',12.5,INK,'start',600)+text(8,100,'skip 3 users',11.5,MUTE,'start')+cells(150,70,['Dan','Eva','Fay'],hi=('Dan',))+text(334,88,'Dan appears twice',12,RED,'start',600)
pg+=text(8,142,'Page 2 by cursor',12.5,INK,'start',600)+text(8,158,'start after Dan',11.5,MUTE,'start')+cells(150,128,['Eva','Fay','Gus'])+text(334,146,'Nobody is repeated or skipped',12,GREEN,'start',600)
B.append(CH('Reading takes a shorter path',
P('Aggregates such as `User` exist to protect changes. A list changes nothing, so it skips them: `ListUsers` goes straight from the database to a small view with an ID, a name and a flag. The email address is not even in it.'),
FIG(svg(660,168,pg,'Offset paging compared with cursor paging'),'Two ways to ask for page 2. The cursor is the last user of the page before, so users who are added earlier in the list do not shift it.'),
code('''		SELECT id, name, confirmed_at IS NOT NULL
		FROM users
		WHERE (name, id) > ($1, $2)
		ORDER BY name, id
		LIMIT $3`,''','internal/adapter/postgres/accounts.go'),
P('The query compares name **and** ID, because two users can share a name. It asks for one row more than the page needs. If that row exists, there is another page. A test reads 10,000 users in pages while others register, and finds each of them exactly once.'),
Q('The cursor is the ID of the last user, and the query needs their name too. What should happen if a client sends an ID that does not exist?','The list has no position to continue from, so it is an error. The store returns `ErrCursorUnknown`, which wraps `ErrInvalid`, and the API answers 422. Starting again at page 1 would hide the mistake.')))
# ---------- 12
real=lambda t='real':'^'+mark(t,1); fake=lambda t:'^'+mark(t,0); no='^<span class="mute">not used</span>'
B.append(CH('Test each layer with as little as possible',
P('The layers decide how you test. The further in the code is, the less a test needs. The rule is: **run real code, and replace only what is slow or outside your control.** Never fake the domain, because it has no side effects to avoid.'),
T(['Test','HTTP','Use case','Domain','Storage'],[
['Rules',no,no,real(),no],['Use cases',no,real(),real(),fake('memory')],['Controller',real(),fake('stub'),'^<span class="mute">types and errors</span>',no],
['Both storage adapters',no,'^<span class="mute">interfaces only</span>',real(),real('each adapter')],['Postgres only',no,real('where needed'),real(),real('Postgres')],['Whole server',real(),real(),real(),real('memory, Postgres')]],widths=(24,14,22,20,20)),
P('Filled labels are the real thing. Outlined labels are replacements.'),
'<h2>Habits worth copying</h2>',
UL('**Same tests, both adapters.** The in-memory adapter is only a fair stand-in if it behaves like Postgres. `adapter/storagetest` runs one set of tests on both.',
'**Make overlap happen.** To test two transactions at once, one test commits the second from inside the first. It does not start threads and hope.',
'**Kill a real process.** What survives a crash can only be shown by a crash.',
'**Watch a test fail.** A test that has never failed might test nothing. The "Break it" boxes in this guide do exactly that.'),
Q('The in-memory adapter runs one transaction at a time. Which chapter\'s problem can it never show?','Chapter 6, two requests at the same time. Its transactions never overlap, so a lost update cannot happen. That is why those tests need Postgres.')))
# ---------- 13
ok='^'+mark('holds',1); part='^'+mark('in part',0)
B.append(CH('What is proven, and when to use it',
P('Architecture advice is easy to state and rarely checked. This project listed its claims and then tested them:'),
T(['Claim','Result','What is still open'],[
['Storage can be replaced',part,'It worked, but the contract had to become stricter'],
['A transaction can safely run again',ok,'–'],
['The database decides what is unique',ok,'With Postgres. The in-memory adapter checks first'],
['No update is lost',ok,'By the version check. Row locks are not tested'],
['No event is lost',ok,'With Postgres, if killed before delivery. A crash of Postgres itself is not tested'],
['Repeated events do no harm',ok,'Four documented cases still send a second mail'],
['Lists sort and page in the query',ok,'Filtering is not tested'],
['Features stay apart',ok,'For imports. One call at run time remains, through `cmd/server`']],widths=(36,13,51)),
'<h2>When to use these layers</h2>',
'<div class="two"><div><h3>Worth it when</h3>'+UL('rules are complex, or mixed up with SQL and HTTP','several entry points share the same rules','you need to test rules without a database')+'</div><div><h3>Skip it when</h3>'+UL('the program mostly stores and shows data','it is an admin screen or a bulk edit','there is only one simple case so far')+'</div></div>',
P('Layers cost files, types and indirection. Start simple, and add a layer when the rules need one. The outbox and the version check are useful without the rest.'),
'<h2>Read the code in this order</h2>',
UL('`internal/domain/accounts/user.go`: the rules','`internal/usecase/accounts/account.go`: the steps, and the interfaces they need','`internal/adapter/postgres/accounts.go`: the version check and the translation of errors','`internal/controller/http.go`: HTTP in and out','`internal/usecase/notifications/notification.go`: one mail per event','`cmd/server/main.go`: how it all fits together',t='ol'),
P('Then read `docs/architecture.md`, and the short decision records in `docs/adr` for the reasons.')))
# ---------- 14
B.append(CH('Answers and terms','<h2>Answers</h2>','<ol class="ans">'+''.join(f'<li>{I(a)}</li>' for q,a in qs)+'</ol>','<h2>Terms</h2>',
T(['Term','Meaning'],[['Adapter','Code that connects the application to a database, mail system or other outside system'],['Aggregate','An object, or a small group of them, that must stay consistent and changes together. Here: `User`'],['At least once','Every event is delivered, and sometimes more than once'],['Idempotent','Safe to repeat: the second time changes nothing'],['Lost update','Two changes start from the same data, and the second overwrites the first'],['Outbox','A table of events that still have to be delivered, saved together with the data'],['Port','Another name for the interface that a layer needs. Here: `AccountStore`, `Mailer`'],['Relay','The loop that delivers events from the outbox'],['Use case','One thing that a user wants to do, from start to end']],widths=(22,78))))
toc='<ol class="toc">'+''.join(f'<li><a href="#c{i+1}">{e(t)}</a><span>{pages.get(str(i+1),"")}</span></li>' for i,t in enumerate(chs))+'</ol>'
hero=[('cmd','cmd'),('controller','controller'),('usecase','usecase'),('domain','domain')]
cover=f'''<section id="cover"><p class="kick">A learning guide</p><div class="title">Clean architecture in Go</div>
<p class="lead">Follow one small program from its business rules to a Postgres server that survives being killed, with a picture for each idea.</p>
<div class="two"><div><h2>Who it is for</h2>{P('You can read Go and have written a small web API. You do not need to know clean architecture or domain-driven design.')}</div>
<div><h2>What you need</h2>{P('The repository `clean-architecture-learn`, Go 1.25 or later, and Docker for the Postgres parts.')}</div></div>
<h2>How to use it</h2>{P('Read the chapters in order with the code open. **Break it** boxes ask you to damage the code and watch a test fail. Undo each change with `git restore .`, which discards all your uncommitted edits. Answers to the questions are in the last chapter.')}
<h2>Contents</h2>{toc}<p class="ver">Describes the code at commit ab87c9e.</p></section>'''
css=(HERE/'style.css').read_text()
open(OUT/'guide.html','w').write(f'<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Clean architecture in Go: a learning guide</title><style>{css}</style></head><body>{cover}{"".join(B)}</body></html>')
print(len(chs),'chapters',fn[0],'figures',len(qs),'questions')
