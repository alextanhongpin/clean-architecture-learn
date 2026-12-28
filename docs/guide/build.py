"""Writes build/guide.html. Stops if a code excerpt no longer matches the examples."""
import re,sys,pathlib,json
from fig import *
HERE=pathlib.Path(__file__).resolve().parent
R=HERE/'examples'
APP='signup/' # The program of part 1. Its paths are printed without this.
OUT=HERE/'build'
pages=json.loads((OUT/'pages.json').read_text()) if (OUT/'pages.json').exists() else {}
def I(s): return re.sub(r'`([^`]+)`',lambda m:f'<code>{e(m[1])}</code>',re.sub(r'\*\*(.+?)\*\*',r'<b>\1</b>',s))
def P(*s): return ''.join(f'<p>{I(x)}</p>' for x in s)
def UL(*s,t='ul'): return f'<{t}>'+''.join(f'<li>{I(x)}</li>' for x in s)+f'</{t}>'
def check(src,f,lines):
    """Stops unless src is in lines, in the same order. '...' stands for lines left out."""
    have=[l.strip() for l in lines if l.strip()]; at=0
    for part in re.split(r'^\s*\.\.\.\s*$',src,flags=re.M):
        want=[l.strip() for l in part.split('\n') if l.strip()]
        while have[at:at+len(want)]!=want:
            at+=1
            if at>len(have): sys.exit(f'NOT IN {f}:\n{part}')
        at+=len(want)
def code(src,f,note='',long=False,cls='',label=''):
    src=src.strip('\n')
    if f: check(src,f,open(R/f))
    def hl(l):
        m=re.search(r'(//|--).*$',l); c=''
        if m: c=f'<i>{e(m[0])}</i>'; l=l[:m.start()]
        l=e(l,quote=False)
        l=re.sub(r'\b(func|return|if|err != nil|type|interface|struct|var|switch|case|default|UPDATE|SET|WHERE|AND)\b',r'<b>\1</b>',l) if f or cls else l
        return l+c
    cap=f'<div class="src">{e(f.removeprefix(APP))}{" · "+e(note) if note else ""}</div>' if f else ''
    if label: cap=f'<div class="src"><b>{label}</b>{" · " if f else ""}{re.sub("</?div[^>]*>","",cap)}</div>'
    return f'<div class="code{" long" if long else ""}{" "+cls if cls else ""}">{cap}<pre>'+'\n'.join(hl(l) for l in src.replace('\t','  ').split('\n'))+'</pre></div>'
def DO(src,f,note=''): return code(src,f,note,cls='do',label='Do')
def DONT(src): return code(src,None,cls='dont',label="Don't")
def decl(f,*starts,note='',long=False):
    """Prints whole declarations of f: from the line that begins with each start to the bracket that closes it."""
    lines=(R/f).read_text().split('\n'); out=[]
    for s in starts:
        i=next((i for i,l in enumerate(lines) if l.startswith(s)),None)
        if i is None: sys.exit(f'NOT IN {f}: {s}')
        j=i
        if lines[i][-1] in '{(':
            while lines[j] not in ('}',')',');'): j+=1
        out.append('\n'.join(lines[i:j+1]))
    return code('\n...\n'.join(out),f,note,long)
def body(f,start):
    lines=(R/f).read_text().split('\n'); i=next(i for i,l in enumerate(lines) if l.startswith(start))
    return '\n'.join(lines[i:lines.index('}',i)+1])
def whole(f): return code((R/f).read_text(),f,long=True)
fn=[0]
def FIG(s,cap): fn[0]+=1; return f'<figure>{s}<figcaption><b>Figure {fn[0]}.</b> {I(cap)}</figcaption></figure>'
def T(head,rows,cls='',widths=()):
    cg='<colgroup>'+''.join(f'<col style="width:{w}%">' for w in widths)+'</colgroup>' if widths else ''
    return f'<table class="{cls}">{cg}<thead><tr>'+''.join(f'<th>{I(h)}</th>' for h in head)+'</tr></thead><tbody>'+''.join('<tr>'+''.join(f'<td>{c[1:] if c.startswith("^") else I(c)}</td>' for c in r)+'</tr>' for r in rows)+'</tbody></table>'
def chip(t,l): bg,fg=C[l]; return f'<span class="chip" style="background:{bg};color:{fg}">{e(t)}</span>'
def mark(t,solid): return f'<span class="chip {"solid" if solid else "open"}">{e(t)}</span>'
def WHATIF(do,then): return f'<aside><h3>What if</h3><p>{I(do)}</p><p><b>Then:</b> {I(then)}</p></aside>'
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
FIG(svg(660,284,nest,'Nested layers with imports pointing inwards to the domain'),'The four layers and the program that connects them. Every arrow is an import, and none points outwards. The colours mean the same layer in every figure of this book.'),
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
P('Go has no keyword for a layer. A package is the tool: the compiler already controls what crosses it. This example has two features, Accounts and Notifications, and each gets its own domain and use case package. This is the whole program:'),
code('''domain/                    error kinds, and a Secret type
  accounts/                user.go, value.go, event.go, errors.go: the rules
  notifications/           notification.go
usecase/
  accounts/                account.go: the steps, and the interfaces they need
  notifications/           notification.go
adapter/
  postgres/                storage in a database
  memory/                  storage for tests, and for a first try
  mail/                    prints each mail, in place of a mail provider
controller/                http.go: HTTP in and out, limit.go: not too many requests
cmd/server/                main.go: connects everything''',None),
P('The line above each piece of code names its file in this tree. Three dots stand for lines that are left out. Two packages are called `accounts`. Where code needs both, `accounts` is the domain and `accountsuc` the use case.'),
FIG(svg(660,440,g,'Import graph of the packages'),'Which package imports which. Adapters serve both features. The features never import each other. Outer packages may also import the domain directly, which is left out here.'),
P('The compiler refuses import cycles, but it would accept a use case that imports a database driver. So a test holds a list of what each package may import, and fails for anything else. A new package fails too, until you decide where it belongs.'),
code('''var allowed = map[string][]string{
	"domain":                {},
	"domain/accounts":       {"domain"},
	...
	"usecase/accounts":      {"domain", "domain/accounts"},''',APP+'dependency_test.go','shortened'),
P('The test walks through the directories, reads the imports of each package with `go/build` from the standard library, and passes them to this function. `root` is the path of the module.'),
decl(APP+'dependency_test.go','func forbidden'),
WHATIF('The package `usecase/accounts` imports `domain/notifications`, because somebody needs a type from there.','the program compiles and works. Only this test fails, with "usecase/accounts must not import …/domain/notifications".'),
Q('Two files in one package: `rules.go` and `sql.go`. Are they two layers?','No. Files in one package see everything in each other, so nothing stops a rule from using SQL. The boundary is the package.')))
# ---------- 3
r=box(8,70,132,58,'controller','controller',size=12.5)+box(266,70,132,58,'usecase','usecase',size=12.5)+box(520,70,132,58,'domain','domain',size=12.5)+box(266,226,132,58,'adapter','adapter',size=12.5)+box(520,226,132,58,'Postgres','ext',mono=False,size=12.5)
r+=text(74,16,'HTTP request',11.5)+line(56,24,56,67)+line(92,67,92,24,dash=True)
r+=line(142,88,263,88)+text(203,80,'token',11.5)+line(263,112,142,112,dash=True)+text(203,130,'error, or none',11.5)
r+=line(400,88,517,88)+text(459,80,'the time',11.5)+line(517,112,400,112,dash=True)+text(459,130,'changed user',11.5)+text(459,146,'and its events',11.5)
r+=line(312,130,312,223)+text(304,172,'hash of the token,',11.5,anchor='end')+text(304,188,'then the changed user',11.5,anchor='end')
r+=line(352,223,352,130,dash=True)+text(360,188,'user, or a domain error',11.5,anchor='start')
r+=line(400,246,517,246)+text(459,238,'SQL',11.5)+line(517,268,400,268,dash=True)+text(459,286,'rows',11.5)
B.append(CH('How the layers work together',
P('Chapter 1 showed who **imports** whom. This is a different question: who **calls** whom while the program runs, and what do they hand over? The use case is in the middle of every request. It is the only layer that talks to both the rules and the storage.'),
FIG(svg(660,296,r,'Calls between the layers while a user confirms an email address'),'A user confirms an email address. Solid arrows are calls, dashed arrows are results. The domain and the adapter never call each other: the use case carries the user from one to the other.'),
T(['Layer','Is called by','Is given','Gives back'],[
['^'+chip('controller','controller'),'The web server','An HTTP request','An HTTP response'],
['^'+chip('usecase','usecase'),'A controller, a command, or the relay that delivers events','Values, such as an email address or a token','A value, a view for reading, or an error. Never a `User`'],
['^'+chip('domain','domain'),'The use case','Values, and the time','A changed `User` with its events, or an error that names the broken rule'],
['^'+chip('adapter','adapter'),'The use case, through an interface that the use case declares','A `User`, events or values','A `User`, a view, or a domain error. Never a row'],
['^'+chip('cmd','cmd'),'The operating system','Settings','Nothing. It builds the parts, hands each what it needs, and starts them']],widths=(15,26,24,35)),
'<h2>Three questions for each line of code</h2>',
UL('**Would it change if the business changed its mind?** It is a rule, so it goes in the domain. "Five minutes" is one.',
'**Would it change with another database or another API format?** Then it is a detail. SQL goes in an adapter, and JSON and status codes in the controller.',
'**Is it about the order of the steps?** Load, ask, save: that is the use case.',t='ol'),
Q('Where does each of these go? (a) A name may have at most 100 characters. (b) The JSON field `name` becomes `full_name`. (c) A transaction runs again after a conflict. (d) A new user is saved together with an event. (e) Tests keep users in memory, the server keeps them in Postgres.','(a) Domain: it is a rule. (b) Controller: it is the format of the API. (c) Adapter: only storage knows what a conflict is. (d) Use case: it is a step. (e) `cmd/server` and the tests choose. The adapters themselves do not know about each other.')))
# ---------- 4
B.append(CH("Do and don't, layer by layer",
P("The same task in every layer: a user sends back a token to confirm an email address. The code under **Do** is from the sign-up program. The code under **Don't** looks reasonable, and most of it works in a quick test. That is why these mistakes are common."),
'<h2>The short version</h2>',
T(['If you see this','in this layer','move it to'],[
['`time.Now()`, `context.Context` or SQL','^'+chip('domain','domain'),'The use case, which passes in values'],
['An `if` about what is allowed','^'+chip('usecase','usecase')+' '+chip('adapter','adapter')+' '+chip('controller','controller'),'A method in the domain'],
['A status code or a JSON tag','^'+chip('domain','domain')+' '+chip('usecase','usecase'),'The controller'],
['`sql.ErrNoRows`','^'+chip('usecase','usecase')+' '+chip('controller','controller'),'The adapter, which returns a domain error'],
['Two store calls in a row','^'+chip('controller','controller'),'A use case, in one transaction'],
['`postgres.Open` or `os.Getenv`','any layer','`cmd/server`']],widths=(36,34,30)),
'<div class="keep">'+'<h2>'+chip('domain','domain')+' decides</h2>'+DO("""func (u *User) ConfirmEmail(now time.Time) error {
	if u.tokenExpired(now) {
		return ErrTokenExpired
	}
	u.state.ConfirmedAt = now
	...
	u.events = append(u.events, EmailConfirmed{UserID: u.state.ID})
	return nil
}""",APP+'domain/accounts/user.go','shortened')+
DONT("""func (u *User) ConfirmEmail(ctx context.Context, db *sql.DB) error {
	if time.Since(u.state.TokenIssuedAt) > ConfirmWithin { // reads the clock
		return errors.New("410 token expired") // knows about HTTP
	}
	_, err := db.ExecContext(ctx, `UPDATE users SET confirmed_at = now() ...`) // saves itself
	return err
}""")+
P('**What goes wrong:** to test the five-minute rule, you now need a database and have to wait five minutes. The domain gets everything it needs as an argument, and only changes itself.')+'</div>',
'<div class="keep">'+'<h2>'+chip('usecase','usecase')+' runs the steps</h2>'+DO("""	return a.inTx(ctx, func(ctx context.Context, store AccountStore) error {
		user, err := store.UserByTokenHash(ctx, accounts.HashToken(token))
		...
		if err := user.ConfirmEmail(a.now()); err != nil {
			return err
		}
		if err := store.UpdateUser(ctx, user); err != nil {
			return err
		}
		return store.AppendEvents(ctx, user.TakeEvents()...)
	})""",APP+'usecase/accounts/account.go','ConfirmEmail, shortened')+
DONT("""	return a.inTx(ctx, func(ctx context.Context, store AccountStore) error {
		user, err := store.UserByTokenHash(ctx, accounts.HashToken(token))
		...
		state := user.State()
		if a.now().Sub(state.TokenIssuedAt) > 5*time.Minute { // decides itself
			return accounts.ErrTokenExpired
		}
		state.ConfirmedAt = a.now() // changes the user behind its back
		return store.UpdateUser(ctx, accounts.RestoreUser(state))
	})""")+
P('**Do** loads the user, asks the domain, and saves. **What goes wrong otherwise:** the rule is now in a second place, and the next use case will copy it again. This copy already differs: it leaves the token in place, so it can be used again, and it records no event. Ask the domain to do it, and do not look inside to decide for it.')+'</div>',
'<div class="keep">'+'<h2>'+chip('adapter','adapter')+' translates</h2>'+DO("""	err := row.Scan(&state.ID, &state.Name, &state.Email, &hash, &issued, &confirmed, &version)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, accounts.ErrUserNotFound
	}
	...
	return accounts.RestoreUser(state), nil""",APP+'adapter/postgres/accounts.go','loadUser, shortened')+
DONT("""	// A rule in SQL
	return tx.loadUser(tx.sql.QueryRowContext(ctx, selectUser+`
		WHERE token_hash = $1 AND token_issued_at > now() - interval '5 minutes'`, hash))""")+
P('**What goes wrong:** a token that is too old now looks like one that never existed, so the user gets "not found" instead of "expired". The adapter in memory needs the same rule, or tests with it prove nothing. An adapter finds what it is asked for, and leaves the decision to the domain.')+'</div>',
'<div class="keep">'+'<h2>'+chip('controller','controller')+' speaks HTTP</h2>'+DO("""func (h *handler) confirmEmail(ctx context.Context, r confirmRequest) (confirmResponse, error) {
	if err := h.accounts.ConfirmEmail(ctx, accounts.Token(r.Token)); err != nil {
		return confirmResponse{}, err
	}
	return confirmResponse{Confirmed: true}, nil
}""",APP+'controller/http.go')+
DONT("""	// Runs the steps itself
	err := h.inTx(ctx, func(ctx context.Context, store accountsuc.AccountStore) error {
		user, err := store.UserByTokenHash(ctx, accounts.HashToken(accounts.Token(r.Token)))
		...
		if err := user.ConfirmEmail(time.Now()); err != nil {
			return err
		}
		return store.UpdateUser(ctx, user)
	})""")+
P('**What goes wrong:** the rule is still in the domain, but the steps are not in the use case. This version forgets to save the events, and nobody notices. A command-line tool cannot call it, because it needs an HTTP request. A controller makes one call, and turns the result into a response.')+'</div>',
'<div class="keep">'+'<h2>'+chip('cmd','cmd')+' connects</h2>'+DO("""	account := accountsuc.NewAccount(store.inTx, store.users)
	notifier := notificationsuc.NewNotifier(store.notifications, mailer)""",APP+'cmd/server/main.go','in connect')+
DONT("""func NewAccount(ctx context.Context) (*Account, error) { // in usecase/accounts
	db, err := postgres.Open(ctx, os.Getenv("DATABASE_URL")) // chooses its own storage
	...
	return &Account{db: db, now: time.Now}, nil
}""")+
P('**What goes wrong:** every test of the use case now needs Postgres. In this program it does not even compile, because `adapter/postgres` already imports the use case, and Go allows no import cycles. A layer says what it needs, and `cmd/server` decides what it gets.')+'</div>'))
# ---------- 5
lanes=[(44,'Client','','ext',76),(180,'controller','','controller',104),(330,'usecase','accounts','usecase',104),(474,'domain','accounts','domain',104),(606,'adapter','storage','adapter',96)]
s3=seq(lanes,[('msg',0,1,'POST /users'),('self',1,'name and email present?'),('msg',1,2,'Register(name, email)'),('msg',2,3,'NewUser(id, …)'),('self',3,'rules + UserRegistered'),('msg',3,2,'user',1),('open',2,4,'one transaction'),('msg',2,4,'CreateUser(user)'),('msg',2,4,'AppendEvents(UserRegistered)'),('close',),('msg',2,1,'user ID',1),('msg',1,0,'201 + ID',1)],'Sequence of a registration')
B.append(CH('Follow one request',
P('Read the code in the order that a request travels. Each layer does one kind of work and hands over.'),
FIG(s3,'Registering a user. Solid arrows are calls, dashed arrows are results. The user and the event are saved together or not at all. No mail is sent yet: chapter 9 explains why.'),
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
	if err != nil {
		return "", err
	}
	return id, nil
}''',APP+'usecase/accounts/account.go'),
P('`inTx` runs a function in a transaction. The use case gets it from outside, together with a way to list users and a clock:'),
decl(APP+'usecase/accounts/account.go','type UnitOfWork','type Account struct'),
P('Notice what is missing: no SQL, no JSON, no status code and no rule about names. The use case only knows the order of the steps.'),
Q('Why does the controller check that the email is present, if the domain checks the email too?','They answer different questions. The controller asks if the request is complete, and can name every missing field (400). The domain asks if the value is allowed (422), and must check on its own, because a command-line tool could call it without the controller.')))
# ---------- 6
st=box(8,92,146,64,'Registered','domain','no token yet',mono=False,size=13)+box(258,92,146,64,'Token issued','domain','hash and time stored',mono=False,size=13)+box(506,92,146,64,'Confirmed','domain','token hash cleared',mono=False,size=13)
st+=line(156,124,255,124)+text(205,115,'IssueToken',11.5,mono=False)+line(406,124,503,124)+text(454,107,'ConfirmEmail',11.5)+text(454,143,'within 5 min',11.5,GREEN,weight=600)
st+=path('M300 90C300 48 362 48 362 88')+text(331,42,'IssueToken again: new hash, new 5 minutes',11.5)
st+=path('M362 158C362 200 300 200 300 160','r')+text(331,206,'ConfirmEmail too late: ErrTokenExpired',11.5,RED)+text(331,223,'RequestConfirmation too early: ErrTokenStillValid',11.5,RED)
st+=path('M548 90C548 48 610 48 610 88','r')+text(579,25,'RequestConfirmation,',11.5,RED)+text(579,42,'IssueToken: refused',11.5,RED)
B.append(CH('Rules live in the domain',
P('A `User` protects its own rules. Its fields are unexported, so other packages can only change it through methods named after what happens. There is no `SetConfirmed`.'),
decl(APP+'domain/accounts/user.go','type User struct','type UserState struct'),
FIG(svg(660,218,'<g transform="translate(0 -12)">'+st+'</g>','States of a user'),'The life of a user. Red arrows are attempts that the domain refuses, and they change nothing. When the token has expired, `RequestConfirmation` asks for a new mail, and sending it issues a new token.'),
code('''func (u *User) tokenExpired(now time.Time) bool {
	return now.Sub(u.state.TokenIssuedAt) > ConfirmWithin
}

// ConfirmEmail confirms the email if the token was issued within ConfirmWithin.
func (u *User) ConfirmEmail(now time.Time) error {
	if u.tokenExpired(now) {
		return ErrTokenExpired
	}
	u.state.ConfirmedAt = now
	u.state.TokenHash = ""
	u.state.TokenIssuedAt = time.Time{}
	u.events = append(u.events, EmailConfirmed{UserID: u.state.ID})
	return nil
}''',APP+'domain/accounts/user.go'),
UL('**The time is an argument, and the limit a constant.** Tests move the clock, not the rule, and never wait.',
'**The method records an event.** The use case saves it with the user.'),
'<h2>Where does a rule belong?</h2>',
T(['The rule needs','Put it in','Example here'],[['One value','A value type','`Email.Validate`'],["One entity's state",'A method on the entity','`User.ConfirmEmail`'],['Data only the database knows','A constraint, reported as a domain error','An email is used once']],widths=(32,38,30)),
'<h2>Test the limit itself</h2>',
P('Each line is one case: is there a token, how long ago was it issued, and which error should come back? The extra `1` is one nanosecond.'),
code('''		"at the limit":   {true, accounts.ConfirmWithin, nil},
		"past the limit": {true, accounts.ConfirmWithin + 1, accounts.ErrTokenExpired},
		"never issued":   {false, 0, accounts.ErrTokenExpired},''',APP+'domain/accounts/user_test.go','cases for ConfirmEmail'),
WHATIF('In `tokenExpired`, somebody writes `>=` instead of `>`.','the case "at the limit" fails. One wrong character, caught without a database.')))
# ---------- 7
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
}''',APP+'usecase/accounts/account.go','shortened'),
P('In Go, a type satisfies an interface by having its methods. The adapter needs no `implements` keyword, but it can ask the compiler to check:'),
code('''	_ accountsuc.AccountStore = (*Tx)(nil)''',APP+'adapter/postgres/postgres.go','in a var block'),
P('The comments matter as much as the methods. They say which domain error each method returns, and that is part of the contract.'),
'<h2>Does it really make storage replaceable?</h2>',
P('The program has two storage adapters, in memory and Postgres, and both pass the same tests. But when Postgres was added, the first contract turned out to be too loose. Two duties had to be written down: return every error that the store returns, and only update a user that you loaded or created in the same transaction. **An interface with one implementation is a guess. The second one tests it.**'),
Q('Why is `AccountStore` declared in `usecase/accounts`, and not in a shared `ports` package or next to the Postgres code?','The caller knows what it needs, so the interface stays small. Next to the Postgres code, the use case would have to import the adapter. A shared package collects methods that no single caller needs.')))
# ---------- 8
ln=[(110,'Request A','','usecase',110),(330,'users row','in Postgres','adapter',110),(550,'Request B','','usecase',110)]
v=seq(ln,[('msg',0,1,'load: version 2'),('msg',2,1,'load: version 2'),('msg',0,1,'UPDATE … version = 2'),('self',1,'1 row changed, now version 3'),('self',0,'commit: 200'),('msg',2,1,'UPDATE … version = 2'),('self',1,'0 rows changed'),('self',2,'roll back, wait 10–50 ms',),('msg',2,1,'run again: find token'),('self',1,'no such token any more'),('self',2,'ErrUserNotFound: 404')],'Two requests confirm the same token',step=27)
B.append(CH('Two requests at the same time',
P('Two requests send the same token at once. Both load the user, both see "not confirmed", and both save. Without protection, both succeed and the second save overwrites the first. This is a **lost update**.'),
FIG(v,'The version check stops the second save. Request B runs again on fresh data and gets the right answer: the token has been used.'),
P('Each row has a version. An update only works if the version is still the one that was loaded:'),
code('''		UPDATE users
		SET name = $3, email = $4, token_hash = $5, token_issued_at = $6, confirmed_at = $7, version = version + 1
		WHERE id = $1 AND version = $2`,
...
	if changed == 0 {
		return errConflict
	}''',APP+'adapter/postgres/accounts.go','UpdateUser, shortened'),
P('`changed` is the number of rows that the statement updated. If it is 0, somebody else was faster, and the adapter starts the whole transaction again:'),
decl(APP+'adapter/postgres/postgres.go','func (db *DB) InTx'),
P('The version never leaves the adapter. The use case only knows that its callback **may run more than once**. So the callback loads the user itself, and never sends mail or calls another system. After five failed runs, the adapter gives up with an error.'),
'<h2>Let the database decide what is unique</h2>',
P('Checking whether an email is free and then inserting leaves a gap between the two steps. Another request can use it. So the Postgres adapter just inserts, and translates the violation into `ErrEmailTaken`. In a test, 20 requests register one address at once: 1 succeeds and 19 are told that it is taken.'),
WHATIF('`UpdateUser` returns `nil` when no row has changed.','both requests get a 200, although one of them saved nothing. Nothing in the log shows it. Only a test in which two transactions overlap can find this mistake.')))
# ---------- 9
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
P('The outbox is a table next to the users table. The event is written in the same transaction as the user, so both exist or neither does.'),
decl(APP+'adapter/postgres/schema.sql','CREATE TABLE IF NOT EXISTS outbox'),
P('A loop called the **relay** reads the oldest event every second, delivers it, and deletes it only after that worked.'),
code('''		if err := handle(ctx, id, event); err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx, `DELETE FROM outbox WHERE id = $1`, id); err != nil {''',APP+'adapter/postgres/outbox.go','inside the loop of Relay'),
UL('**The price is repetition.** If the server stops after delivering and before deleting, the event is delivered again. This is called **at least once**, and chapter 10 deals with it.',
'**Order has a price too.** The relay stops at the first failure, so one event that keeps failing holds up all later mail. So the log has to name it, and somebody has to repair its cause or delete it.',
'**One relay at a time.** With several servers, a lock in Postgres makes sure that only one delivers.'),
Q('With the in-memory adapter, does the outbox still protect against a crash?','No. The outbox is only as durable as where it is stored. In memory, the users and the events disappear together. That is consistent, but nothing survives.')))
# ---------- 10
l8=[(54,'relay','adapter','adapter',84),(186,'cmd/server','','cmd',100),(336,'usecase','notifications','usecase',112),(484,'usecase','accounts','usecase',104),(610,'adapter','mail','adapter',84)]
s8=seq(l8,[('msg',0,1,'event 1'),('msg',1,2,'SendConfirmation'),('self',2,'1. result for event 1? No'),('msg',2,3,'2. issue()'),('self',3,'store hash of new token'),('msg',3,2,'address, raw token',1),('msg',2,4,'3. send the mail'),('msg',4,2,'accepted',1),('self',2,'4. store result: sent'),('msg',2,1,'done',1),('msg',1,0,'done',1),('self',0,'delete event 1')],'Delivery of UserRegistered to Notifications',step=26)
B.append(CH('Two features, one event',
P('Accounts knows when a user registers. Notifications knows how to send a mail once. Neither imports the other, so `cmd/server` connects them: it takes the event from the relay and calls Notifications.'),
FIG(s8,'One delivery. `issue` is a function that `cmd/server` passes in, so Notifications can get a token without knowing that Accounts exists.'),
'<h2>Why look for a result first?</h2>',
P('Steps 1 and 2 cannot be swapped. A new token replaces the old one. If the event arrives twice and a token is created first, the token already in the inbox stops working, and the second mail is never sent.'),
decl(APP+'usecase/notifications/notification.go','func (n *Notifier) SendConfirmation'),
'<h2>Why is the token not in the event?</h2>',
P('Then the raw token would be stored in the outbox, where anyone who can read the database could use it. Instead the token is created just before the mail is sent, and only its SHA-256 hash is stored. The type `domain.Secret` prints as `[REDACTED]`, so it cannot reach a log by accident.'),
WHATIF('`SendConfirmation` calls `issue` first, and `FindNotification` after it.','one delivery still works, so a simple test passes. The second delivery of the same event replaces the token and then stops, because a mail was already sent. The user has a mail with a token that no longer works. A test has to deliver the event twice and then use the token.')))
# ---------- 11
k=''; xs=[8,140,272,404,536]; names=[('Save user','and event'),('Store hash','of new token'),('Send','the mail'),('Store','the result'),('Delete','the event')]
for x,(a,b),l in zip(xs,names,['adapter']*5): k+=box(x,14,112,44,a,l,b,mono=False,size=12)
for x in xs[1:]: k+=line(x-19,36,x-3,36)
outs=[(42,['Nothing was','saved. The','client gets','no success.'],1),(130,['Delivered after','the restart.','One mail.'],1),(262,['A new token','replaces the','old hash.','One mail.'],1),(394,['A second mail.','Only the newest','token works.'],0),(526,['Result found.','No second mail.'],1)]
for x,t,ok in outs:
    k+=f'<line x1="{x}" y1="{62}" x2="{x}" y2="96" stroke="{RED}" stroke-width="1.4" stroke-dasharray="4 3"/>'+cross(x,104,6)
    for i,z in enumerate(t): k+=text(x,130+i*16,z,11.5,GREEN if ok else RED,weight=600 if i==0 else 400)
B.append(CH('What if the server dies here?',
P('A good way to judge a design is to stop it at every step and ask what is left. With Postgres, the sign-up program has five places to look at.'),
FIG(svg(660,186,k,'Outcome of a crash at each step'),'A red cross marks where the server is killed, and the text says what happens after a restart. The first cross is during the first save, the others are between two steps.'),
P('No case loses the mail. One case sends it twice, and **no design can avoid that**: the mail system and the database cannot commit together. The choice is between "maybe twice" and "maybe never", and for a confirmation mail, twice is better.'),
'<h2>How to test a crash</h2>',
T(['Killed','What the test does'],[
['Before the event is delivered','Starts a real server and registers a user, while nothing is delivered yet. Kills the server with SIGKILL and starts it again. The mail arrives, and its token works'],
['After sending, before the result is stored','Makes the store fail once, when it saves the result. Delivers the event again and expects a second mail'],
['After the result, before the delete','Delivers one event twice and expects one mail'],
['During the first save','Makes the transaction fail, and checks that neither the user nor the event is stored']],widths=(32,68)),
P('Only the first test needs a real kill. It shows that nothing important was still in the memory of the process. The others stop the code at one exact step, which a kill cannot do reliably.'),
Q('Would it help to store the result before sending the mail?','It would turn "maybe twice" into "maybe never". If the server died between the two steps, the result would say `sent`, and nobody would send the mail.')))
# ---------- 12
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
P('There are only four **kinds**, and every specific error wraps one. The controller looks at the kind, so a new error needs no change there. Chapter 22 has the one exception.'),
T(['Kind','Example','Status'],[['`ErrInvalid`','`ErrEmailFormat`: email is malformed','422'],['`ErrNotFound`','`ErrUserNotFound`: no user has this token','404'],['`ErrConflict`','`ErrEmailTaken`: email is taken','409'],['`ErrExpired`','`ErrTokenExpired`: older than five minutes','410'],['none','Lost connection, or a bug','500']],widths=(22,60,18)),
code('''	ErrEmailTaken       = fmt.Errorf("%w: email is taken", domain.ErrConflict)''',APP+'domain/accounts/errors.go'),
code('''	case errors.Is(err, domain.ErrInvalid):
		status = http.StatusUnprocessableEntity
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrConflict):
		status = http.StatusConflict
	case errors.Is(err, domain.ErrExpired):
		status = http.StatusGone
	default:
		h.logger.ErrorContext(r.Context(), "request failed", "route", r.Pattern, "error", err)
		h.respond(w, r, http.StatusInternalServerError, errorResponse{Error: "internal error"})
		return
	}''',APP+'controller/http.go','the switch in fail, the only place that turns errors into status codes'),
'<h2>Exercise: a limit on names</h2>',
P('Names longer than 100 characters must be refused. This is how a user is created today. What would you add, and which other files have to change? Decide before you read on.'),
decl(APP+'domain/accounts/user.go','func NewUser'),
P('One new error, and one new check:'),
code('''// errors.go
ErrNameLength = fmt.Errorf("%w: name is longer than 100 characters", domain.ErrInvalid)

// user.go, in NewUser
if utf8.RuneCountInString(name) > 100 {
	errs = append(errs, ErrNameLength)
}''',None),
P('The API now answers 422 with "invalid: name is longer than 100 characters". Two files in the domain change, and nothing in the use case, the adapters or the controller. That is what the layers are for.')))
# ---------- 13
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
decl(APP+'usecase/accounts/account.go','type UserView struct'),
FIG(svg(660,168,pg,'Offset paging compared with cursor paging'),'Two ways to ask for page 2. The cursor is the last user of the page before, so users who are added earlier in the list do not shift it.'),
code('''		SELECT id, name, confirmed_at IS NOT NULL
		FROM users
		WHERE (name, id) > ($1, $2)
		ORDER BY name, id
		LIMIT $3`,''',APP+'adapter/postgres/accounts.go'),
P('The query compares name **and** ID, because two users can share a name. It asks for one row more than the page needs. If that row exists, there is another page. A test reads 10,000 users in pages while others register, and finds each of them exactly once.'),
Q('The cursor is the ID of the last user, and the query needs their name too. What should happen if a client sends an ID that does not exist?','The list has no position to continue from, so it is an error. The store returns `ErrCursorUnknown`, which wraps `ErrInvalid`, and the API answers 422. Starting again at page 1 would hide the mistake.')))
# ---------- 14
real=lambda t='real':'^'+mark(t,1); fake=lambda t:'^'+mark(t,0); no='^<span class="mute">not used</span>'
B.append(CH('Test each layer with as little as possible',
P('The layers decide how you test. The further in the code is, the less a test needs. The rule is: **run real code, and replace only what is slow or outside your control.** Never fake the domain, because it has no side effects to avoid.'),
T(['Test','HTTP','Use case','Domain','Storage'],[
['Rules',no,no,real(),no],['Use cases',no,real(),real(),fake('memory')],['Controller',real(),fake('stub'),'^<span class="mute">types and errors</span>',no],
['Both storage adapters',no,'^<span class="mute">interfaces only</span>',real(),real('each adapter')],['Postgres only',no,real('where needed'),real(),real('Postgres')],['Whole server',real(),real(),real(),real('memory, Postgres')]],widths=(24,14,22,20,20)),
P('Filled labels are the real thing. Outlined labels are replacements.'),
'<h2>Habits worth copying</h2>',
UL('**Same tests, both adapters.** The in-memory adapter is only a fair stand-in if it behaves like Postgres. So one set of tests runs on both.',
'**Make overlap happen.** To test two transactions at once, one test commits the second from inside the first. It does not start threads and hope.',
'**Kill a real process.** What survives a crash can only be shown by a crash.',
'**Watch a test fail.** A test that has never failed might test nothing. So make the mistake on purpose, see the test fail, and undo it. The "What if" boxes in this book are such mistakes.'),
Q('The in-memory adapter runs one transaction at a time. Which chapter\'s problem can it never show?','Chapter 8, two requests at the same time. Its transactions never overlap, so a lost update cannot happen. That is why those tests need Postgres.')))
# ---------- 15
ok='^'+mark('holds',1); part='^'+mark('in part',0)
B.append(CH('What is proven, and when to use it',
P('Architecture advice is easy to state and rarely checked. These are the claims of part 1, and what the tests of the sign-up program showed:'),
T(['Claim','Result','What is still open'],[
['Storage can be replaced',part,'It worked, but the contract had to become stricter'],
['A transaction can safely run again',ok,'–'],
['The database decides what is unique',ok,'With Postgres. The in-memory adapter checks first'],
['No update is lost',ok,'By the version check. Only the example in chapter 18 uses row locks'],
['No event is lost',ok,'With Postgres, if killed before delivery. A crash of Postgres itself is not tested'],
['Repeated events do no harm',ok,'A second mail is still possible, as chapter 11 shows'],
['Lists sort and page in the query',ok,'Filtering is not tested'],
['Features stay apart',ok,'For imports. One call at run time remains, through `cmd/server`']],widths=(36,13,51)),
'<h2>When to use these layers</h2>',
'<div class="two"><div><h3>Worth it when</h3>'+UL('rules are complex, or mixed up with SQL and HTTP','several entry points share the same rules','you need to test rules without a database')+'</div><div><h3>Skip it when</h3>'+UL('the program mostly stores and shows data','it is an admin screen or a bulk edit','there is only one simple case so far')+'</div></div>',
P('Layers cost files, types and indirection. Start simple, and add a layer when the rules need one: chapter 23 shows the signs. The outbox and the version check are useful without the rest.'),
'<h2>Build your own in this order</h2>',
UL('**The domain**, with tests. It needs nothing else','**The use case**, and the interfaces it needs','**An adapter in memory**, so that the use case can run in tests','**The controller**, tested with a stub in place of the use case','**The program** that connects them. Now you can try it by hand','**The database adapter**. It has to pass the tests that the one in memory passes',t='ol'),
P('The rules come first, because they are the reason for the program. The database comes last, when you know what you have to store.')))
# ---------- Part 2
def count(*files): return sum(1 for f in files for l in open(R/f) if l.strip())
# ---------- 16
before=['returns/before/handler.go']; after=['returns/order.go','returns/usecase/return.go','returns/postgres/orders.go','returns/controller/http.go']
b=text(120,16,'One function, in the order it runs',12.5,INK,weight=600)+text(520,16,'The same work in four packages',12.5,INK,weight=600)
b+=f'<rect x="8" y="28" width="224" height="244" rx="5" fill="none" stroke="#46505C" stroke-width="1.2"/>'
R4={'controller':(36,'controller','HTTP in and out'),'usecase':(98,'usecase','the order of the steps'),'domain':(160,'returns','the rule'),'adapter':(222,'postgres','SQL')}
for l,(y,t,s) in R4.items(): b+=box(400,y,240,46,t,l,s)
for k,(t,l) in enumerate([('read the JSON','controller'),('SELECT the order','adapter'),('delivered? returned? 30 days?','domain'),('UPDATE the order','adapter'),('send the mail','usecase'),('choose a status code','controller')]):
    y=36+k*39; b+=box(16,y,208,33,t,l,mono=False,size=11.5)+line(235,y+16,397,R4[l][0]+23)
B.append(CH('Before and after: one handler',
P('The chapters of this part have small examples of their own. Each teaches one new thing, and you can read them in any order. In every example, the top directory is the domain package, and its subdirectories are the other layers: `returns/order.go` holds a rule, and `returns/postgres` the SQL.'),
P('The first feature: a shop takes an order back within 30 days of delivery, and mails a return label. Here it is written twice. Both versions pass the same HTTP test.'),
FIG(svg(660,280,b,'One handler split into four packages'),'The colours show which layer each step belongs to. On the left, the rule can only be reached through a request and a query. On the right, a test can call it directly.'),
'<h2>Before: everything in one place</h2>',
P('The handler holds a database connection in `h.DB` and a function that sends mail in `h.SendMail`. `h.fail` logs an error and answers 500.'),
code(body('returns/before/handler.go','func (h *Handler) ServeHTTP'),'returns/before/handler.go',long=True),
'<h2>After: the rule</h2>',
decl('returns/order.go','const ReturnWithin','type OrderState struct','func (o *Order) Return'),
'<h2>After: the steps</h2>',
decl('returns/usecase/return.go','func (r *Returns) Return'),
P('The SQL is now in `returns/postgres`, and the JSON and the status codes are in `returns/controller`. Both are the same lines as before, in another place.'),
'<h2>What a test of the 30 days needs</h2>',
T(['','One handler','In layers'],[
['Set-up','Postgres, a table, a row, an HTTP request and a mail function','An `Order` and a time'],
['Clock','The real one. The test can only check a minute before and a minute after the limit','An argument. The test checks exactly 30 days, and one nanosecond more']],widths=(18,42,40)),
WHATIF('Somebody writes `>=` instead of `>` in the check of the 30 days.','in layers, the test at exactly 30 days fails. In the handler, **every test still passes**, because no test can hit the exact moment.'),
'<h2>What the split costs</h2>',
T(['','One handler','In layers'],[
['Files and packages',str(len(before)),str(len(after))],
['Lines that are not empty',str(count(*before)),str(count(*after))],
['Interfaces','0','3: `Store`, `Mailer`, `Returns`'],
['To read one request','Top to bottom','Four files, and the code that connects them']],widths=(34,26,40)),
P('For one rule and one caller, the handler is a fair choice. The split pays when rules are added, or when a second caller needs them.'),
P('**The split does not repair the design.** If the mail system is down, both versions have already saved the return, the label is lost, and a second try answers "already returned". The cure is the outbox of chapter 9, and it would help the handler just as much.'),
Q('Your team has 40 handlers like the first version. Would you split them all?','No. Split the ones with rules that change or that are hard to test, and do it when you work on them anyway. A handler that only reads and writes gains nothing: see chapter 23.')))
# ---------- 17
def slots(x,y,n,new=0):
    """Ten places for items. New items are dashed, and those over the limit are red."""
    o=''
    for i in range(max(10,n+new)):
        f,s=C['domain'] if i<n else C['bad'] if i>=10 else ('#FFF6E3',C['domain'][1]) if i<n+new else ('#FFFFFF','#8FA3BA')
        o+=f'<rect x="{x+i*24}" y="{y}" width="20" height="24" rx="3" fill="{f}" stroke="{s}"{" stroke-dasharray=\"3 2\"" if n<=i<n+new else ""}/>'
    return o+line(x+238,y-7,x+238,y+31,'r',True,False)
o5=text(8,16,'A caller changes the lines itself',12.5,RED,'start',600)
o5+=box(8,28,150,44,'Line: cups','domain','6 items, at most 10? Yes',size=11.5)+box(8,82,150,44,'Line: spoons','domain','6 items, at most 10? Yes',size=11.5)
o5+=line(161,50,205,70)+line(161,104,205,84)+text(228,81,'6 + 6',12.5,INK,weight=600)+line(252,77,284,77)
o5+=slots(290,64,6,6)+text(290,50,'the order holds 12',11.5,RED,'start')+text(528,50,'limit',11.5,RED)
o5+=text(8,160,'The caller asks the order',12.5,GREEN,'start',600)
o5+=box(8,172,150,44,'AddLine(spoons, 4)','domain','6 + 4: allowed',size=11.5)+line(161,194,282,194,'g')+slots(290,182,6,4)
o5+=box(8,226,150,44,'AddLine(spoons, 5)','domain','6 + 5: ErrTooManyItems',size=11.5)+line(161,248,262,248,'r')+cross(272,248)+slots(290,236,6)+text(540,252,'nothing changes',11.5,RED,'start')
B.append(CH('An order and its lines',
P('An order in a shop holds at most 10 items over all its lines, uses one currency, and cannot change after it is placed. A line cannot check any of that, because it knows only itself. So the rules need an object that sees all lines.'),
FIG(svg(660,276,o5,'Two valid lines make an invalid order, unless they are added through the order'),'Each square is one item, and the dashed ones are new. Each line is fine alone, and the order still breaks its limit. Only the order can count.'),
P('`Order` is the **root** of an aggregate: the lines are part of it, and other packages reach them only through its methods.'),
decl('orders/order.go','const MaxItems','type Order struct','type Line struct'),
code('''func (o *Order) AddLine(product string, quantity int, price Money) error {
	if o.placed {
		return ErrPlaced
	}
	if quantity < 1 {
		return ErrQuantity
	}
	if quantity > MaxItems-o.Items() {
		return ErrTooManyItems
	}
	total, err := o.total.Add(price.Times(quantity))
	if err != nil {
		return err
	}
	o.lines = append(o.lines, Line{product, quantity, price})
	o.total = total
	return nil
}''','orders/order.go',long=True),
UL('**All checks come before the first change.** A refused line leaves the order as it was, and the test checks that.',
'**There is one door.** With a second way to add lines, each rule would have to be written twice.',
'**Storage follows the same border.** The order and its lines are loaded and saved together, in one transaction. This example leaves storage out.'),
'<h2>Money is a value, not a number</h2>',
P('An amount without a currency is only half of the information. `Money` keeps both, and its fields are unexported, so nobody can change one alone. The rule about mixing currencies lives in the type, and `AddLine` gets it for free.'),
code('''func (m Money) Add(other Money) (Money, error) {
	if m.currency != other.currency {
		return Money{}, ErrCurrency
	}
	return Money{m.cents + other.cents, m.currency}, nil
}''','orders/money.go','Add'),
P('`Money` counts whole cents. A `float64` cannot hold most decimal fractions exactly: with two variables of 0.1 and 0.2, Go says that their sum is not equal to 0.3. '),
'<h2>The copy that keeps the door shut</h2>',
P('`Lines` returns `slices.Clone(o.lines)`. A Go slice points at shared memory, so without the copy, a caller could write into the order and pass by every rule.'),
code('''	order.Lines()[0].Quantity = 12
	if got := order.Items(); got != 6 {
		t.Errorf("a caller changed the order to %d items, want 6", got)
	}''','orders/order_test.go','the order holds 6 cups'),
WHATIF('`Lines` returns `o.lines` itself.','this test fails with "a caller changed the order to 12 items, want 6". Try it: chapter 24 prints this example in full, and it needs no database.'),
Q('The order belongs to a customer. Should `Order` hold the whole `Customer`, or only an ID?','Only the ID. No rule of the order needs the customer, and a customer changes on their own, for example when they move. An aggregate holds what its rules need and no more. Otherwise two orders of one customer could not be saved at the same time.')))
# ---------- 18
wl=[(100,'Transfer 1','80 to Bob','usecase',112),(330,"Ann's row",'in Postgres','adapter',112),(560,'Transfer 2','80 to Cem','usecase',112)]
w1=seq(wl,[('msg',0,1,'load: 100'),('msg',2,1,'load: 100'),('self',0,'100 − 80 = 20'),('self',2,'100 − 80 = 20'),('msg',0,1,'save 20, Bob gets 80, commit'),('msg',2,1,'save 20, Cem gets 80, commit'),('self',1,'Ann 20 + Bob 80 + Cem 80 = 180','bad')],'Two transfers without a lock create money',step=24)
w2=seq(wl,[('msg',0,1,'load and lock: 100'),('msg',2,1,'load and lock: must wait'),('msg',0,1,'save 20, Bob gets 80, commit'),('msg',1,2,'the lock is free: 20',1),('self',2,'20 < 80: ErrNotEnoughBalance'),('self',1,'Ann 20 + Bob 80 + Cem 0 = 100','adapter')],'The lock makes the second transfer wait',step=24)
B.append(CH('A transfer between two wallets',
P('Moving money changes two wallets. Each is an aggregate of its own, and the rule belongs to neither. So it is a plain function that takes both:'),
decl('wallets/wallet.go','type Cents','type Wallet struct','type WalletState struct'),
code('''func Transfer(from, to *Wallet, amount Cents) error {
	if amount <= 0 {
		return ErrAmount
	}
	if from.state.ID == to.state.ID {
		return ErrSameWallet
	}
	if from.state.Balance < amount {
		return ErrNotEnoughBalance
	}
	from.state.Balance -= amount
	to.state.Balance += amount
	return nil
}''','wallets/wallet.go'),
P('It needs no database and no fake to test. The use case loads both wallets, calls it, and saves both **in one transaction**. The usual advice is to change one aggregate per transaction and tell others with an event. Here that would leave a moment in which the money is in neither wallet. When a rule cannot bear that moment, one transaction is the simpler answer.'),
decl('wallets/usecase/transfer.go','func (t *Transfers) Transfer'),
'<h2>What goes wrong when two transfers run at once</h2>',
FIG(w1,'Ann has 100 and the others have nothing. Both transfers are correct on what they loaded, and 80 appears from nowhere.'),
P('The rule was checked twice, and passed twice, on a balance that was already old. A constraint `CHECK (balance >= 0)` does not help either: 20 is a fine balance.'),
'<h2>Lock what the rule depends on</h2>',
FIG(w2,'The second transfer waits, then loads the balance that the first one left. The rule now sees the truth.'),
code('''		SELECT id, balance
		FROM wallets
		WHERE id IN ($1, $2)
		ORDER BY id
		FOR UPDATE`, a, b)''','wallets/postgres/wallets.go','LockWallets'),
P('`FOR UPDATE` locks the rows until the transaction ends. The use case does not know about SQL, but its interface says what it relies on: until the transaction ends, no other one can load these wallets through `LockWallets`.'),
P('**Why sort?** If one transfer locks Ann and then wants Bob, while another locks Bob and then wants Ann, both would wait forever. That is a **deadlock**. Postgres notices it and stops one with error 40P01, and that transfer has to be tried again. If everybody locks in the same order, it cannot happen.'),
T(['','Version check (chapter 8)','Row lock (here)'],[
['The second request','Runs again on fresh data','Waits, then runs once'],
['It can fail because','It lost too many times in a row','Locks are taken in different orders'],
['Good when','Conflicts are rare','Many requests change the same row']],widths=(24,38,38)),
WHATIF('`LockWallets` loads the rows without `FOR UPDATE`.','every test with one transfer at a time still passes. When two overlap, both succeed, and Ann, Bob and Cem end with 20, 80 and 80. The test for this holds the first transfer open after it has loaded, and starts the second.'),
Q('The transfer also has to send Ann a receipt by mail. Where does that go?','Not in the transaction: the rows would stay locked while the mail system answers, and a rollback cannot take a mail back. Save an event in the same transaction and send the mail from the outbox, as in chapter 9.')))
# ---------- 19
r7=''
for d in range(8,16): r7+=text(178+(d-8)*60,16,f'{d} Mar',11.5,MUTE)+f'<line x1="{178+(d-8)*60}" y1="24" x2="{178+(d-8)*60}" y2="196" stroke="#D5DBE2"/>'
def stay(y,a,z,label,layer,note,ok):
    x=178+(a-8)*60; bg,fg=C[layer]
    return text(8,y+16,label,12,INK,'start',600)+f'<rect x="{x+1}" y="{y}" width="{(z-a)*60-2}" height="24" rx="4" fill="{bg}" stroke="{fg}"/>'+text(x+(z-a)*30,y+16.5,note,11.5,fg,weight=600)
r7+=stay(32,10,13,'Ann, stored','adapter','10 to 13 March',1)
r7+=f'<rect x="298" y="60" width="180" height="136" fill="#D3F0E0" opacity=".35"/>'
r7+=stay(70,12,15,'Bob','bad','shares one night',0)+stay(102,9,14,'Cem','bad','shares all three',0)+stay(134,13,14,'Dan','ext','fits',1)+stay(166,8,10,'Eva','ext','fits',1)
c7=[(100,'Ann','','usecase',100),(330,'bookings','in Postgres','adapter',110),(560,'Bob','','usecase',100)]
s7=seq(c7,[('msg',0,1,'room 7 free from 10 to 13?'),('msg',1,0,'yes',1),('msg',2,1,'room 7 free from 10 to 13?'),('msg',1,2,'yes',1),('msg',0,1,'INSERT, commit'),('msg',2,1,'INSERT, commit'),('self',1,'two bookings for one bed','bad')],'Checking first and inserting second books twice',step=24)
B.append(CH('Two guests, one room',
P('A room can be booked once per night. Chapter 8 let the database decide that an email is used only once. Here equality is not enough: two stays may differ in every date and still collide.'),
FIG(svg(660,200,r7,'Which stays overlap with a stored booking'),"The question is whether two stays share a night. Dan arrives on the day that Ann leaves, and that is fine: the day of departure is not part of the stay."),
'<h2>Asking first does not work</h2>',
FIG(s7,'Both ask before either has saved. Both get an honest answer, and both act on it. A test without the constraint below ended just like this.'),
P('A row lock, as in the last chapter, does not help: there is no row yet that both could lock. But Postgres can hold the rule itself. An **exclusion constraint** refuses a row if it clashes with a stored one. The operator `&&` means "overlaps".'),
decl('rooms/postgres/schema.sql','CREATE TABLE bookings'),
P('`nights` is a range of dates that leaves out the day of departure. The room is written as a range of one number, so that this works without an extension. The rule is still a business rule. Only its place is new: the domain checks what one booking can know, that a stay has at least one night, and the database checks what needs all bookings.'),
'<h2>The adapter translates the answer</h2>',
code('''		INSERT INTO bookings (id, room, nights)
		VALUES ($1, $2, daterange($3, $4, '[)'))
		ON CONFLICT ON CONSTRAINT bookings_no_overlap DO NOTHING`,
...
	if inserted == 0 {
		return rooms.ErrRoomTaken
	}''','rooms/postgres/bookings.go','CreateBooking, shortened'),
P('`inserted` is the number of new rows. If it is 0, the room is taken. The use case gets `ErrRoomTaken`, a conflict, and never learns how it was found out. In a test, 20 guests ask for one room at the same time: 1 gets it and 19 are told that it is taken.'),
P('**Why not a plain `INSERT`, and translate its error?** That is what chapter 8 does for emails, and our first version did it here too. But with an exclusion constraint, two plain inserts can end up waiting for each other. Under load, some requests failed with "deadlock detected" and not with a clear answer. `ON CONFLICT` avoided it in our tests. We only found out by running many requests at once.'),
WHATIF('`CreateBooking` has no `ON CONFLICT` line.','the constraint still refuses the second booking, so no room is booked twice. But the refusal now arrives as a database error that nobody translates, and the guest sees "internal error" instead of "room is taken".'),
Q('Should the booking page still show which rooms are free?','Yes. It helps the guest to choose. It is a hint that may be out of date a second later, and the constraint makes the decision.')))
# ---------- 20
p8=box(8,62,150,56,'Pending','domain','saved before the call',mono=False,size=13)+box(490,8,162,50,'Paid','domain','the customer was charged',mono=False,size=13)+box(490,122,162,50,'Declined','domain','never charged',mono=False,size=13)
p8+=line(160,78,487,36)+text(308,40,'answer: paid',11.5)+line(160,102,487,146)+text(308,150,'answer: declined',11.5)
p8+=path('M60 60C60 18 112 18 112 58','r')+text(88,18,'no answer: ask again, same key',11.5,RED)
p8+=line(571,61,571,119,'r',True,False)+cross(571,90)+text(560,94,'never',11.5,RED,'end')
c8=[(80,'Checkout','','usecase',100),(290,'Store','','adapter',100),(560,'Provider','','ext',100)]
s8b=seq(c8,[('msg',0,1,'StartPayment: pending, key K1'),('msg',0,2,'Charge(K1, 5.00)'),('self',2,'charges 5.00, remembers K1'),('msg',2,0,'the answer is lost',1),('self',0,'outcome unknown: stay pending','bad'),('msg',0,1,'later: which are pending?'),('msg',1,0,'the payment with K1',1),('msg',0,2,'Charge(K1, 5.00)'),('self',2,'knows K1: no new charge'),('msg',2,0,'paid',1),('msg',0,1,'SavePayment: paid')],'A lost answer and a second request with the same key',step=24)
B.append(CH('Paying through a provider',
P('A payment provider is another company on the other end of a network. It can charge the customer and still leave you without an answer. Then "it failed" is a guess, and trying again may charge twice.'),
FIG(svg(660,178,p8,'States of a payment'),'`Pending` is not a failure. It says that we do not know, and that somebody has to ask. The two outcomes never change into each other.'),
'<h2>Ask again, with the same key</h2>',
FIG(s8b,'The customer is charged once, although `Charge` runs twice.'),
P('An **idempotency key** makes this work. It is a name for the payment, made up before the first call and sent with every attempt. A provider that supports keys returns the first outcome when it sees one again. If yours does not, look for a way to ask about a payment before you repeat it.'),
decl('payments/usecase/checkout.go','type Provider interface','func (c *Checkout) Pay'),
P('`Pay` saves the payment **before** it calls the provider. The rest is in `settle`, which `Resume` calls too, for every payment that is still pending:'),
code('''	outcome, err := c.provider.Charge(ctx, row.ID, row.Cents)
	if err != nil {
		return payments.Pending, fmt.Errorf("outcome of payment %s is unknown: %w", row.ID, err)
	}
	if err := payment.Settle(outcome); err != nil {
		return payments.Pending, err
	}
	if err := c.store.SavePayment(ctx, payment); err != nil {
		return payments.Pending, err
	}
	return outcome, nil''','payments/usecase/checkout.go','settle, without its first lines'),
'<h2>Why the call is not in a transaction</h2>',
P('Put the call inside a transaction, and two things go wrong. The transaction, with its locks, stays open for as long as the provider needs. And a rollback removes your record of the payment, but not the charge. So the interface has no transaction at all. Each method of `Store` is one, and the call sits between two of them:'),
T(['It stops','What is left','What `Resume` does'],[
['Before the call','A pending payment, no charge','Charges for the first time'],
['During the call, or before the outcome is saved','A pending payment, perhaps a charge','Sends the same key and learns the outcome'],
['After the outcome is saved','A paid or declined payment','Nothing']],widths=(36,30,34)),
P('An order has at most one payment here. So if the customer clicks twice, `StartPayment` returns the first one, with the first key. A test starts 20 payments for one order at once, and the customer is charged once.'),
P('**What the example does not show.** The provider is a stand-in that keeps its promise about keys. The store is in memory, so no test kills a process. In a real shop, something must call `Resume` regularly, and a declined customer will want to try another card.'),
WHATIF('`settle` makes up a new key for every call, and does not send `row.ID`.','everything works until an answer is lost. Then the provider sees a key that it does not know, and charges the customer again: two charges of 5.00 for one order. A test needs a provider that charges and then loses its answer.')))
# ---------- 21
def way(y,head,parts):
    o=text(8,y,head,12.5,INK,'start',600)
    for (x,w),(a,l,s) in zip([(8,138),(176,138),(480,172)],parts): o+=box(x,y+10,w,50,a,l,s,mono=False,size=11.5)
    return o
e9=way(18,'Over HTTP',[('POST /users','ext','one user as JSON'),('controller','controller','decodes, checks fields'),('409','ext','conflict: email is taken')])
e9+=way(152,'From a file',[('users.csv','ext','one user per line'),('importusers/controller','controller','reads lines'),('line 5: conflict …','ext','and goes on with line 6')])
e9+=line(148,53,173,53)+line(148,187,173,187)
e9+=box(344,84,108,72,'Register','usecase',('returns','ErrEmailTaken'))
e9+=line(316,58,352,82)+line(316,182,352,158)+line(440,82,477,58,dash=True)+line(440,158,477,182,dash=True)
B.append(CH('A second way in',
P('A partner sends a file with users, and somebody has to load it. The rules are the same as for the web API. This example is a second command for the sign-up program of part 1. It is called `importusers`, and it calls the same `Register`, **unchanged**.'),
FIG(svg(660,220,e9,'HTTP and a file use the same use case and turn its error into different answers'),'Both ways in call the same method and get the same error. Each says it in its own language. Solid arrows are calls, dashed arrows are results.'),
T(['Unchanged','New'],[
['`domain/accounts`: the rules about names and emails','`cmd/importusers/controller`: reads lines, reports refused ones'],
['`usecase/accounts`: `Register`, with its transaction','`cmd/importusers/main.go`: arguments, exit code, connects the parts'],
['`adapter/postgres`: the unique email, the outbox',''],
['The mail: a server on the same database finds the events and sends it','']],widths=(50,50)),
code('''		_, err = users.Register(ctx, fields[0], accounts.Email(fields[1]))
		switch {
		case err == nil:
			registered++
		case errors.Is(err, domain.ErrInvalid), errors.Is(err, domain.ErrConflict):
			refused++
			fmt.Fprintf(out, "line %d: %s\\n", line, strings.ReplaceAll(err.Error(), "\\n", "; "))
		default:
			return fmt.Errorf("line %d: %w", line, err)
		}''',APP+'cmd/importusers/controller/csv.go','the loop over the lines'),
P('The error kinds of chapter 12 do the work again. A broken rule concerns one line, so the import reports it and goes on. An error without a kind, such as a lost connection, concerns every line, so it stops.'),
'<div class="keep"><h2>What the web controller had been doing</h2>',
P('The HTTP controller refuses an empty name before the use case runs. The import does not check, and nothing bad happens, because the domain checks too. Here is a file with two bad lines and one repeated user, and what the command prints:'),
code('''Ann,ann@example.com
Bob,bob
,
"Cem, Jr.",cem@example.com
Ann,ann@example.com''',None),
code('''line 2: invalid: email is malformed
line 3: invalid: name is required; invalid: email is malformed
line 5: conflict: email is taken
2 registered, 3 refused''',None),'</div>',
P('If a rule had lived in the HTTP controller only, the file would have been a way around it. **A second way in shows which rules were in the wrong place.** Access rules are different. They belong to each way in, and this command has none.'),
'<h2>Connect it</h2>',
code('''	account := accountsuc.NewAccount(func(ctx context.Context, fn func(context.Context, accountsuc.AccountStore) error) error {
		return db.InTx(ctx, func(ctx context.Context, tx *postgres.Tx) error { return fn(ctx, tx) })
	}, db)
	return controller.Import(ctx, account, file, out)''',APP+'cmd/importusers/main.go'),
P('The command sends no mail. `Register` leaves an event in the outbox for each user, and the running server delivers it. The server knows nothing about the file.'),
Q('The database goes away in the middle of a long file. The command stops with an error. Is it safe to run it again on the same file?','Yes. Each user is saved in a transaction of their own, so the lines before the failure are complete. The second run reports them as "email is taken" and registers the rest. A test imports one file twice.')))
# ---------- 22
def bar(x,w,t,on): f,g=C['domain'] if on else ('#FFFFFF','#8FA3BA'); return f'<rect x="{x}" y="70" width="{w}" height="26" rx="4" fill="{f}" stroke="{g}"{"" if on else " stroke-dasharray=\"4 3\""}/>'+text(x+w/2,87.5,t,11.5,g if on else MUTE,weight=600 if on else 400)
t0=bar(80,180,'token 1 works: 5 minutes',1)+bar(260,150,'token 1 has expired',0)+bar(410,96,'token 2 works',1)+bar(530,122,'no such user',0)
t0+=text(8,46,'Client',12,INK,'start',600)+text(8,87.5,'User',12,INK,'start',600)+text(8,150,'Rule',12,INK,'start',600)
t0+=text(293,14,'the same user, over time',11.5,MUTE)+text(591,14,'unknown address',11.5,MUTE)
for x,w,a,l in ((170,146,('ErrTokenStillValid','no mail'),'bad'),(330,156,('ConfirmationRequested','mail 2'),'domain'),(591,122,('ErrUserNotFound','no mail'),'bad')):
    t0+=box(x-42,26,84,28,'202','ext',size=12)+line(x,55,x,68)+line(x,98,x,122)+box(x-w/2,124,w,42,a[0],l,a[1],size=11)
t0+=path('M410 145C458 145 458 130 458 99')
B.append(CH('Add a feature, layer by layer',
P('Back to the sign-up program. Imagine it without the method `RequestConfirmation` of chapter 6. A user whose token has expired is stuck: no second mail comes, and they cannot register again, because their email is taken. So the program needs a new feature, `POST /confirmation-mails` with an email address. This chapter adds it one layer at a time, from the inside out.'),
'<h2>1. Domain: when is a new mail allowed?</h2>',
FIG(svg(660,170,t0,'When a request for a new mail is accepted'),'Two requests for the same user, and one for an address that nobody registered. The rule treats them differently, and the client cannot tell: the answer is 202 each time.'),
code('''func (u *User) RequestConfirmation(now time.Time) error {
	if u.Confirmed() {
		return ErrAlreadyConfirmed
	}
	if !u.tokenExpired(now) {
		return ErrTokenStillValid
	}
	u.events = append(u.events, ConfirmationRequested{UserID: u.state.ID})
	return nil
}''',APP+'domain/accounts/user.go'),
P('Start here, with a test, and without thinking of HTTP. The second check is a business rule that is easy to forget: without it, a stranger could fill somebody\'s inbox. The limit of five minutes is already there, so the new method and `ConfirmEmail` share `tokenExpired`.'),
P('The method sends nothing and creates no token. It records a new event, `ConfirmationRequested`, that holds only the user ID.'),
'<h2>2. Use case: find, ask, save</h2>',
code('''		user, err := store.UserByEmail(ctx, email)
		if err != nil {
			return err
		}
		if err := user.RequestConfirmation(a.now()); err != nil {
			return err
		}
		return store.AppendEvents(ctx, user.TakeEvents()...)''',APP+'usecase/accounts/account.go'),
P('Before these lines, the use case checks that the address is well formed. To find a user by email, `AccountStore` gets one more method, `UserByEmail`. From now on the compiler leads you: nothing that calls itself an `AccountStore` builds until it has the method.'),
'<h2>3. Adapters: one test, two answers</h2>',
P('Write the test once, and run it on both adapters. It says what "find by email" means: the whole user, `ErrUserNotFound` for an unknown address, and the right to update the user in the same transaction.'),
code('''	return tx.loadUser(tx.sql.QueryRowContext(ctx, selectUser+`WHERE email = $1`, email))''',APP+'adapter/postgres/accounts.go'),
code('''	case accounts.ConfirmationRequested:
		eventType, p.UserID = typeConfirmationRequested, e.UserID''',APP+'adapter/postgres/outbox.go'),
P('The second excerpt is easy to miss, because **the compiler does not ask for it**. Postgres stores events as text, and an unknown event is an error. The shared tests catch it: they send the new event through the outbox of each adapter. The code that reads events needs the same addition. Events that an older server has stored must still be readable, so the names of the old types stay as they are. The tables do not change.'),
'<h2>4. Controller: say the same to everybody</h2>',
code('''	switch {
	case errors.Is(err, accounts.ErrUserNotFound),
		errors.Is(err, accounts.ErrAlreadyConfirmed),
		errors.Is(err, accounts.ErrTokenStillValid):
	case err != nil:
		return confirmationMailResponse{}, err
	}''',APP+'controller/http.go'),
P('The use case tells the truth, because another caller, such as a support tool, may need it. The controller faces strangers, so it hides the reason. This is the exception to chapter 12: here the kind of an error would say too much. After these lines, everybody gets a 202 and "if this address needs a new confirmation mail, it is on its way". A malformed address still gives a 422, and a failing database a 500, because neither says who is registered.'),
'<h2>5. cmd/server: deliver the event</h2>',
code('''		case accounts.ConfirmationRequested:
			user = e.UserID
			err = notifier.SendConfirmation(ctx, id, issue(account, e.UserID))''',APP+'cmd/server/main.go'),
P('Notifications does not change at all. It already sends one mail per event, and this is a new event with a new ID. Forget these lines, and the event blocks the outbox with the error "unhandled event". So one test has to go the whole way, from the request to the second mail.'),
'<h2>What it took</h2>',T(['Step','What is new','What tells you if you forget it'],[
['1. Domain','One method, one event, one error','Its own test, which you write first'],
['2. Use case','One method, and one more in `AccountStore`','A test on the in-memory adapter'],
['3. Adapters','One query in each. In Postgres, a name for the stored event','The compiler for the query, the shared tests for the event'],
['4. Controller','One route, and one answer for everybody','A test that compares the answers'],
['5. cmd/server','One more case','A test from the request to the mail'],
['Notifications, tables','Nothing','–']],widths=(22,42,36)),
P('The rule is a small part of it. Most of the work is asking for the user in a new way, and answering carefully. The domain can be finished and tested before anything else exists. Steps 2 and 3 go together, because the use case tests run on the in-memory adapter.'),
'<h2>What the feature does not promise</h2>',
UL('**Anyone can ask.** A stranger who knows the address of an unconfirmed user can have a mail sent to it every five minutes. Each mail replaces the token before it.',
'**The limit is per server.** The controller also limits requests, in `limit.go`: one a minute for an address, and 10 at once for a client. Whoever asks more often gets a 429. Each server counts for itself, in memory.',
'**Registration still tells.** `POST /users` answers "email is taken" with a 409, so a stranger can ask there. The new endpoint does not make this worse, but it does not make the addresses secret either.',
'**Time may tell.** A request that is accepted writes to the database, and the others do not. We compared the answers, not how long they take.',
'**Old servers do not know the new event.** An old server that shares the database cannot read it, and its relay stops there. Update every server before the first request.'),
WHATIF('The controller forgets `accounts.ErrAlreadyConfirmed` in its list.','a request for a confirmed user is answered with a 409, "email is already confirmed". A stranger can now find out who is registered. That is why the test compares the answers for all kinds of addresses.'),
Q('The token has expired, and the user clicks the button twice within half a second. How many mails do they get, and which token works?','One mail, and its token works. The second click gets a 429 from the limit in the controller. The rule alone would allow both, because a request does not change the user: each would leave an event and send a mail, and only the token in the second would work. That still happens if the clicks reach two servers. To rule it out, the domain would have to store when it was last asked, and the table would need a new column.')))
# ---------- 23
def trip(y,head,parts,w):
    o=text(8,y,head,12.5,INK,'start',600); g=(644-len(parts)*w)/(len(parts)-1)
    for i,(a,l,s) in enumerate(parts):
        x=8+i*(w+g); o+=box(round(x),y+12,w,50,a,l,s,mono=False,size=11.5)
        if i: o+=line(round(x-g+2),y+37,round(x-3),y+37)
    return o
n1=trip(18,'Transaction script',[('PUT /tags/1','ext','"last chance"'),('handler','cmd','"last chance"'),('UPDATE tags','ext','"last chance"')],108)
n1+=trip(112,'In layers',[('PUT /tags/1','ext','"last chance"'),('controller','controller','"last chance"'),('use case','usecase','"last chance"'),('postgres','adapter','"last chance"'),('UPDATE tags','ext','"last chance"')],108)
sl=['tags/script/tags.go']; ll=['tags/layered/tag.go','tags/layered/usecase/tags.go','tags/layered/postgres/tags.go','tags/layered/controller/http.go']
B.append(CH('When not to do this',
P('An admin wants a screen that lists the tags of a shop and renames them. There is no rule: what the admin types is stored. Here are both versions again, and again they pass the same test.'),
FIG(svg(660,180,n1,'A name passes through every layer unchanged'),'Follow the value. The controller checks that there is a name. After that, no layer adds or decides anything. The domain is left out, because it holds no rule.'),
code('''		result, err := db.ExecContext(r.Context(), `UPDATE tags SET name = $2 WHERE id = $1`, id, in.Name)''','tags/script/tags.go','the script: SQL in the handler'),
code('''func (t *Tags) Rename(ctx context.Context, id int64, name string) error {
	return t.store.RenameTag(ctx, id, name)
}''','tags/layered/usecase/tags.go','in layers: the use case only passes it on'),
P(f'The script has {count(*sl)} lines in one file. The layered version has {count(*ll)} in {len(ll)} files, and a new field has to be added in most of them. For that price you get nothing here, because there is no rule to test. A handler that runs one SQL statement is called a **transaction script**. For a screen like this, it is the better design.'),
'<h2>Signs that it is time for a layer</h2>',
P('Add one when something hurts, and add only the one that helps.'),
T(['You notice','Add','Chapter'],[
['A change is allowed or not, depending on what is stored','A domain type with a method','4 and 14'],
['You want to test a rule, and need a database and a request for it','A domain package','14'],
['A second program needs the same steps','A use case','19'],
['One change has to write to several tables, or leave an event','A use case with a transaction','7 and 16'],
['The SQL gets in the way of reading the steps','An adapter behind an interface','5']],widths=(54,33,13)),
P('These steps are small, because the script is small. Going back is harder: nobody dares to remove a layer that others already import.'),
Q('The admin now asks: "A tag that is used by a product on sale must not be renamed." Is that a reason for all four layers?','Not yet. It is one rule about stored data, and one caller. The `UPDATE` can carry it as a condition, with a clear message when no row changes. When the third rule of this kind arrives, or a second caller, move the rules into a domain type.')))
# ---------- 24
B.append(CH('One example to run',
P('This is the whole order example of chapter 17, with its tests. It needs Go 1.25 or later, and nothing else. Make a new directory with these files in it:'),
code('''book/
  orders/
    money.go
    order.go
    order_test.go''',None),
P('In `book`, make a module and run the tests:'),
code('''go mod init example.com/book
go test ./...''',None),
P('Then make a mistake on purpose, and see which test finds it. Some to try: return `o.lines` from `Lines`, write `>=` instead of `>` in the check of `MaxItems`, or add the line in `AddLine` before the check of the currency.'),
whole('orders/money.go'),whole('orders/order.go'),whole('orders/order_test.go')))
# ---------- 25
B.append(CH('Answers and terms','<h2>Answers</h2>','<ol class="ans">'+''.join(f'<li>{I(a)}</li>' for q,a in qs)+'</ol>','<h2>Terms</h2>',
T(['Term','Meaning'],[['Adapter','Code that connects the application to a database, mail system or other outside system'],['Aggregate','An object, or a small group of them, that must stay consistent and changes together. Here: `User`, and `Order` with its lines'],['At least once','Every event is delivered, and sometimes more than once'],['Deadlock','Two transactions wait for each other, and neither can go on'],['Exclusion constraint','A Postgres rule that refuses a row if it clashes with a stored one, for example because dates overlap'],['Idempotency key','A name for one request, sent again with every repeat, so that the receiver acts once'],['Idempotent','Safe to repeat: the second time changes nothing'],['Lost update','Two changes start from the same data, and the second overwrites the first'],['Outbox','A table of events that still have to be delivered, saved together with the data'],['Port','Another name for the interface that a layer needs. Here: `AccountStore`, `Mailer`'],['Relay','The loop that delivers events from the outbox'],['Row lock','Stops other transactions from changing a row, or locking it, until the transaction ends'],['Transaction script','A function that handles one request with SQL, without layers'],['Use case','One thing that a user wants to do, from start to end'],['Value object','A value with its rules and no identity, such as `Money` or `Email`']],widths=(22,78))))
def toc(a,b): return f'<ol class="toc" style="counter-reset:t {a-1}">'+''.join(f'<li><a href="#c{i}">{e(chs[i-1])}</a><span>{pages.get(str(i),"")}</span></li>' for i in range(a,b+1))+'</ol>'
cover=f'''<section id="cover"><p class="kick">A learning guide</p><div class="title">Clean architecture in Go</div>
<p class="lead">Follow one small program from its business rules to a Postgres server that survives being killed, with a picture for each idea. Then see the same ideas at work in eight worked examples.</p>
<div class="two"><div><h2>Who it is for</h2>{P('You can read Go and have written a small web API. You do not need to know clean architecture or domain-driven design.')}</div>
<div><h2>What you need</h2>{P('Only this book: the code it talks about is printed next to the text. To run the example in chapter 24, you need Go 1.25 or later.')}</div></div>
<h2>How to use it</h2>{P('Read part 1 in order. It follows one program, which signs up users. The chapters of part 2 build on it, but not on each other. **What if** boxes make one small mistake in the code and show what it costs. Try to guess before you read the answer. Answers to the questions are in the last chapter.')}
<div class="two"><div><h2>Part 1: One program</h2>{toc(1,15)}</div><div><h2>Part 2: Worked examples</h2>{toc(16,23)}<h2>At the end</h2>{toc(24,25)}</div></div></section>'''
css=(HERE/'style.css').read_text()
html=f'<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Clean architecture in Go: a learning guide</title><style>{css}</style></head><body>{cover}{"".join(B)}</body></html>'
# The reader has only the book, so it must not send them to files or commands elsewhere.
if m:=re.search(r'clean-architecture-learn|internal/|docs/|\bmake (run|test|db)|\bgit |repository|\bTest(?!s?\b|ing\b)\w+(?=</code>)',html): sys.exit(f'NOT STANDALONE: …{html[max(0,m.start()-80):m.end()+40]}…')
(OUT/'guide.html').write_text(html)
print(len(chs),'chapters',fn[0],'figures',len(qs),'questions')
