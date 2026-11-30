package httpapi

const adminCSS = `
:root{
  --bg:#151515;--panel:#1e1e1e;--panel2:#252525;--panel3:#2d2d2d;
  --border:#363636;--text:#f1f1f1;--muted:#9b9b9b;--accent:#0087ea;
  --accent2:#1a9cff;--danger:#e5534b;--ok:#3fb950;--radius:10px;
  color-scheme:dark;
}
*{box-sizing:border-box}
html,body{margin:0;min-height:100%;background:var(--bg);color:var(--text);
  font:14px/1.45 -apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,Helvetica,Arial,sans-serif}
button,input,select,textarea{font:inherit;color:inherit}
button{cursor:pointer}
a{color:var(--accent2);text-decoration:none}
.app{display:flex;min-height:100vh}
.sidebar{width:228px;flex:0 0 228px;background:var(--panel);border-right:1px solid var(--border);
  padding:18px 12px;display:flex;flex-direction:column;gap:6px;position:sticky;top:0;height:100vh}
.brand{display:flex;align-items:center;gap:10px;padding:6px 10px 20px;font-weight:700;font-size:16px;letter-spacing:.2px}
.brand svg{width:26px;height:26px}
.brand small{display:block;color:var(--muted);font-size:11px;font-weight:500;letter-spacing:.6px;text-transform:uppercase}
.nav{display:flex;flex-direction:column;gap:2px}
.nav button{display:flex;align-items:center;gap:10px;width:100%;padding:10px 12px;border:0;border-radius:8px;
  background:transparent;color:var(--muted);text-align:left;font-weight:500}
.nav button:hover{background:var(--panel2);color:var(--text)}
.nav button.active{background:var(--panel3);color:var(--text)}
.nav svg{width:17px;height:17px;opacity:.85}
.sidebar .spacer{flex:1}
.sidebar .who{color:var(--muted);font-size:12px;padding:10px 12px;border-top:1px solid var(--border)}
.main{flex:1;min-width:0;padding:22px 28px 40px}
.top{display:flex;align-items:center;justify-content:space-between;gap:16px;margin-bottom:18px}
h1{font-size:21px;margin:0;font-weight:650}
h2{font-size:15px;margin:0 0 12px}
.muted{color:var(--muted)}
.panel{background:var(--panel);border:1px solid var(--border);border-radius:var(--radius);padding:18px;margin-bottom:16px}
.row{display:flex;gap:10px;align-items:center;flex-wrap:wrap}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(220px,1fr));gap:12px}
label.field{display:flex;flex-direction:column;gap:6px;font-size:12px;color:var(--muted)}
input,select,textarea{background:var(--panel2);border:1px solid var(--border);border-radius:7px;padding:9px 10px;
  color:var(--text);outline:none;min-width:0}
input:focus,select:focus,textarea:focus{border-color:var(--accent)}
button.primary{background:var(--accent);border:1px solid var(--accent);color:#fff;border-radius:7px;padding:9px 14px;font-weight:600}
button.primary:hover{background:var(--accent2)}
button.ghost{background:var(--panel2);border:1px solid var(--border);color:var(--text);border-radius:7px;padding:8px 12px}
button.ghost:hover{border-color:#4a4a4a}
button.danger{background:transparent;border:1px solid #5b2b2b;color:#ff8b84;border-radius:7px;padding:7px 10px}
button.danger:hover{background:#3a1d1d}
table{width:100%;border-collapse:collapse}
th,td{text-align:left;padding:10px 8px;border-bottom:1px solid var(--border);vertical-align:middle}
th{font-size:11px;text-transform:uppercase;letter-spacing:.6px;color:var(--muted);font-weight:600}
tr:last-child td{border-bottom:0}
.badge{display:inline-flex;align-items:center;padding:2px 7px;border-radius:999px;background:var(--panel3);color:var(--muted);font-size:11px}
.badge.admin{background:#0b3a5a;color:#8ed1ff}
.badge.ok{background:#16351f;color:#93e6a1}
.badge.bad{background:#3a1d1d;color:#ff9b95}
.empty{padding:26px;text-align:center;color:var(--muted);border:1px dashed var(--border);border-radius:8px}
.hint{font-size:12px;color:var(--muted)}
.toast{position:fixed;right:22px;bottom:22px;background:var(--panel3);border:1px solid var(--border);
  padding:10px 14px;border-radius:8px;box-shadow:0 8px 30px rgba(0,0,0,.4);display:none;max-width:360px}
.toast.show{display:block}
.modal{position:fixed;inset:0;background:rgba(0,0,0,.62);display:none;align-items:center;justify-content:center;padding:20px;z-index:20}
.modal.show{display:flex}
.modal .card{background:var(--panel);border:1px solid var(--border);border-radius:12px;width:520px;max-width:100%;padding:20px}
.modal .card h2{margin-bottom:14px}
.actions{display:flex;justify-content:flex-end;gap:8px;margin-top:16px}
.setting{display:grid;grid-template-columns:minmax(220px,1fr) minmax(180px,1.3fr);gap:12px;align-items:center;
  padding:9px 0;border-bottom:1px solid var(--border)}
.setting:last-child{border-bottom:0}
.setting code{font-size:12px;color:#b9d9ef;word-break:break-all}
.login{min-height:100vh;display:flex;align-items:center;justify-content:center;padding:24px}
.login .card{width:380px;max-width:100%;background:var(--panel);border:1px solid var(--border);border-radius:14px;padding:26px}
.login .brand{padding:0 0 18px}
.login .field{margin-bottom:12px}
.error{color:#ff9b95;background:#3a1d1d;border:1px solid #5b2b2b;padding:8px 10px;border-radius:7px;margin-bottom:12px}
@media(max-width:760px){.app{display:block}.sidebar{width:auto;height:auto;position:static;flex-direction:row;align-items:center;overflow:auto}
 .brand{padding:0 10px}.nav{flex-direction:row}.sidebar .spacer,.sidebar .who{display:none}.main{padding:16px}}
`

const adminPanelHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Boond Admin</title><style>` + adminCSS + `</style></head>
<body>
<div class="app">
  <aside class="sidebar">
    <div class="brand"><svg viewBox="0 0 32 32" fill="none"><path d="M16 3.5c4.8 6.2 8.5 10.4 8.5 15A8.5 8.5 0 0 1 16 27a8.5 8.5 0 0 1-8.5-8.5c0-4.6 3.7-8.8 8.5-15Z" fill="#0087ea"/><path d="M16 8.5c3 4 5.3 6.9 5.3 10a5.3 5.3 0 0 1-10.6 0c0-3.1 2.3-6 5.3-10Z" fill="#7cc7ff"/></svg><div>Boond<small>Admin console</small></div></div>
    <nav class="nav">
      <button data-tab="users" class="active">Users</button>
      <button data-tab="settings">Environment</button>
      <button data-tab="backups">Backups</button>
      <button data-tab="database">Database</button>
    </nav>
    <div class="spacer"></div>
    <div class="who">Signed in as <strong>__ADMIN_USER__</strong></div>
    <a href="/admin/logout" style="padding:9px 12px;color:var(--muted)">Sign out</a>
  </aside>
  <main class="main">
    <div class="top"><h1 id="title">Users</h1><span class="muted" id="subtitle">Manage accounts</span></div>

    <section id="tab-users">
      <div class="panel">
        <div class="row" style="justify-content:space-between">
          <div><h2>Accounts</h2><div class="hint">Create, edit, reset passwords, grant admin, or delete users.</div></div>
          <button class="primary" id="new-user">New user</button>
        </div>
      </div>
      <div class="panel"><div id="users-table"></div></div>
    </section>

    <section id="tab-settings" hidden>
      <div class="panel">
        <h2>Environment overrides</h2>
        <div class="hint">Saved values override <code>.env</code> after the server restarts. Database URL and secrets used to reach the database cannot be changed here.</div>
      </div>
      <div class="panel"><div id="settings-list"></div>
        <div class="actions"><button class="primary" id="save-settings">Save and restart later</button></div>
      </div>
    </section>

    <section id="tab-backups" hidden>
      <div class="panel">
        <div class="row" style="justify-content:space-between"><div><h2>Backups</h2><div class="hint">Download or delete local and S3 backup archives.</div></div><button class="ghost" id="refresh-backups">Refresh</button></div>
      </div>
      <div class="panel"><div id="backups-table"></div></div>
    </section>

    <section id="tab-database" hidden>
      <div class="panel">
        <h2>PostgreSQL dump</h2>
        <div class="hint">Runs <code>pg_dump</code> with the configured database URL. The archive may contain personal data; store it safely.</div>
        <div class="actions" style="justify-content:flex-start"><button class="primary" id="dump-db">Download SQL dump</button></div>
      </div>
    </section>
  </main>
</div>

<div class="modal" id="user-modal"><div class="card">
  <h2 id="modal-title">New user</h2>
  <div class="grid">
    <label class="field">Username<input id="u-name" autocomplete="off"></label>
    <label class="field">Email<input id="u-email" type="email" autocomplete="off"></label>
    <label class="field">Full name<input id="u-full" autocomplete="off"></label>
    <label class="field">Password<input id="u-password" type="password" autocomplete="new-password"><span class="hint">Leave blank on edit to keep it.</span></label>
  </div>
  <label class="row" style="margin-top:12px"><input id="u-admin" type="checkbox" style="width:auto"> Administrator</label>
  <div class="actions"><button class="ghost" id="cancel-user">Cancel</button><button class="primary" id="save-user">Save</button></div>
</div></div>

<div class="toast" id="toast"></div>
<script>
(function(){
  var state={tab:'users',users:[],settings:[],backups:[],editing:null};
  var $=function(id){return document.getElementById(id)};
  function toast(msg,bad){var t=$('toast');t.textContent=msg;t.className='toast show';t.style.borderColor=bad?'#5b2b2b':'#2f5d3a';setTimeout(function(){t.className='toast'},3200)}
  function api(method,path,body){return fetch('/admin/api/'+path,{method:method,headers:{'Content-Type':'application/json'},credentials:'same-origin',body:body?JSON.stringify(body):undefined}).then(function(r){return r.text().then(function(t){var d={};try{d=JSON.parse(t)}catch(e){d={errorMessage:t}}if(!r.ok)throw new Error(d.errorMessage||d.error||('HTTP '+r.status));return d})})}
  function esc(v){return v==null?'':String(v)}
  function cell(row,text){var td=document.createElement('td');td.textContent=esc(text);row.appendChild(td);return td}
  function showTab(name){state.tab=name;document.querySelectorAll('.nav button').forEach(function(b){b.classList.toggle('active',b.dataset.tab===name)});['users','settings','backups','database'].forEach(function(n){$('tab-'+n).hidden=n!==name});$('title').textContent={users:'Users',settings:'Environment',backups:'Backups',database:'Database'}[name];$('subtitle').textContent={users:'Manage accounts',settings:'Persisted overrides',backups:'Archives and S3',database:'Maintenance'}[name];if(name==='settings')loadSettings();if(name==='backups')loadBackups()}
  document.querySelectorAll('.nav button').forEach(function(b){b.onclick=function(){showTab(b.dataset.tab)}});
  function loadUsers(){api('GET','users').then(function(d){state.users=d.items||[];var box=$('users-table');box.innerHTML='';if(!state.users.length){box.innerHTML='<div class="empty">No users yet.</div>';return}var t=document.createElement('table');var head=document.createElement('tr');['Username','Email','Name','Role','Status',''].forEach(function(h){var th=document.createElement('th');th.textContent=h;head.appendChild(th)});t.appendChild(head);state.users.forEach(function(u){var tr=document.createElement('tr');cell(tr,u.name);cell(tr,u.email);cell(tr,u.fullName);var role=document.createElement('td');var b=document.createElement('span');b.className='badge '+(u.admin?'admin':'');b.textContent=u.admin?'admin':'user';role.appendChild(b);tr.appendChild(role);var st=document.createElement('td');var s=document.createElement('span');s.className='badge '+(u.emailConfirmed?'ok':'bad');s.textContent=u.emailConfirmed?'confirmed':'pending';st.appendChild(s);tr.appendChild(st);var td=document.createElement('td');td.style.textAlign='right';var e=document.createElement('button');e.className='ghost';e.textContent='Edit';e.onclick=function(){editUser(u)};td.appendChild(e);var x=document.createElement('button');x.className='danger';x.textContent='Delete';x.style.marginLeft='6px';x.onclick=function(){delUser(u)};td.appendChild(x);tr.appendChild(td);t.appendChild(tr)});box.appendChild(t)}).catch(function(e){toast(e.message,true)})}
  function editUser(u){state.editing=u||null;$('modal-title').textContent=u?'Edit user':'New user';$('u-name').value=u?u.name:'';$('u-email').value=u?u.email:'';$('u-full').value=u?u.fullName:'';$('u-password').value='';$('u-admin').checked=!!(u&&u.admin);$('user-modal').classList.add('show')}
  $('new-user').onclick=function(){editUser(null)};$('cancel-user').onclick=function(){$('user-modal').classList.remove('show')};
  $('save-user').onclick=function(){var body={name:$('u-name').value,email:$('u-email').value,fullName:$('u-full').value,password:$('u-password').value,admin:$('u-admin').checked};var p=state.editing?api('PUT','users/'+state.editing.id,body):api('POST','users',body);p.then(function(){$('user-modal').classList.remove('show');toast('User saved');loadUsers()}).catch(function(e){toast(e.message,true)})}
  function delUser(u){if(!confirm('Delete '+u.name+'? This revokes access and schedules account purge.'))return;api('DELETE','users/'+u.id).then(function(){toast('User deleted');loadUsers()}).catch(function(e){toast(e.message,true)})}
  function loadSettings(){api('GET','settings').then(function(d){state.settings=d.items||[];var box=$('settings-list');box.innerHTML='';state.settings.forEach(function(it){var row=document.createElement('div');row.className='setting';var left=document.createElement('div');left.innerHTML='<code></code>';left.querySelector('code').textContent=it.key;if(it.overridden){var b=document.createElement('span');b.className='badge admin';b.textContent=' overridden';left.appendChild(b)}var input=document.createElement('input');input.dataset.key=it.key;input.dataset.initial=it.secret?'':(it.value||'');input.dataset.secret=it.secret?'1':'';input.value=it.value||'';if(it.secret)input.type='password';input.placeholder=it.secret?(it.overridden?'stored (leave blank to keep)':'not set'):'';row.appendChild(left);row.appendChild(input);box.appendChild(row)})}).catch(function(e){toast(e.message,true)})}
  $('save-settings').onclick=function(){var body={};document.querySelectorAll('#settings-list input').forEach(function(i){if(i.dataset.secret&&i.value==='')return;if(!i.dataset.secret&&i.value===i.dataset.initial)return;body[i.dataset.key]=i.value});api('PUT','settings',body).then(function(d){toast(d.restartRequired?'Saved. Restart the server to apply.':'Saved')}).catch(function(e){toast(e.message,true)})};
  function loadBackups(){api('GET','backups').then(function(d){state.backups=d.items||[];var box=$('backups-table');box.innerHTML='';if(!state.backups.length){box.innerHTML='<div class="empty">No backups yet.</div>';return}var t=document.createElement('table');var h=document.createElement('tr');['User','Created','Status','Size',''].forEach(function(x){var th=document.createElement('th');th.textContent=x;h.appendChild(th)});t.appendChild(h);state.backups.forEach(function(b){var tr=document.createElement('tr');cell(tr,b.username);cell(tr,b.created?new Date(b.created).toLocaleString():'');cell(tr,b.status);cell(tr,Math.round((b.size||0)/1024)+' KB');var td=document.createElement('td');td.style.textAlign='right';var a=document.createElement('a');a.className='ghost';a.href='/admin/api/backups/'+b.id+'/download';a.textContent='Download';a.style.padding='7px 10px';td.appendChild(a);var x=document.createElement('button');x.className='danger';x.textContent='Delete';x.style.marginLeft='6px';x.onclick=function(){if(!confirm('Delete this backup?'))return;api('DELETE','backups/'+b.id).then(function(){toast('Backup deleted');loadBackups()}).catch(function(e){toast(e.message,true)})};td.appendChild(x);tr.appendChild(td);t.appendChild(tr)});box.appendChild(t)}).catch(function(e){toast(e.message,true)})}
  $('refresh-backups').onclick=loadBackups;
  $('dump-db').onclick=function(){window.location='/admin/api/dump'};
  loadUsers();
})();
</script>
</body></html>`

const adminLoginHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Boond Admin — Sign in</title><style>` + adminCSS + `</style></head>
<body><div class="login"><div class="card">
  <div class="brand"><svg viewBox="0 0 32 32" fill="none"><path d="M16 3.5c4.8 6.2 8.5 10.4 8.5 15A8.5 8.5 0 0 1 16 27a8.5 8.5 0 0 1-8.5-8.5c0-4.6 3.7-8.8 8.5-15Z" fill="#0087ea"/><path d="M16 8.5c3 4 5.3 6.9 5.3 10a5.3 5.3 0 0 1-10.6 0c0-3.1 2.3-6 5.3-10Z" fill="#7cc7ff"/></svg><div>Boond<small>Admin console</small></div></div>
  <div id="err" class="error" style="display:none">Invalid administrator credentials.</div>
  <form method="post" action="/admin/login">
    <label class="field">Username or email<input name="email" autocomplete="username" autofocus required></label>
    <label class="field">Password<input name="password" type="password" autocomplete="current-password" required></label>
    <button class="primary" type="submit" style="width:100%;margin-top:14px">Sign in</button>
  </form>
</div></div>
<script>(function(){var q=new URLSearchParams(location.search),e=q.get('error');if(!e)return;var el=document.getElementById('err');if(e==='notadmin')el.textContent='That session is not an administrator. Sign in with an admin account.';else if(e==='tfa')el.textContent='This admin has 2FA enabled. Sign in through the main app first, then open /admin.';el.style.display='block'})();</script>
</body></html>`
