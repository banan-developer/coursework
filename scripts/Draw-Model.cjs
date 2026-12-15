// Documentation generator; the application does not depend on this script.
const fs = require('node:fs');
const path = require('node:path');
const root = path.resolve(__dirname, '..');
const entities = [
  { name:'users', title:'Пользователи', x:680, y:100, rows:[
    ['int','id','PK','Код пользователя'], ['string','login','UK','Логин'], ['string','password','','Хеш пароля'],
    ['string','name','','Имя'], ['string','about','','Описание'], ['string','sex','','Пол'],
    ['string','role','','Учебный статус'], ['string','group_name','','Учебная группа'],
    ['string','avatar_url','','Аватар *'], ['string','access_role','','Права user / admin *']
  ]},
  { name:'friends', title:'Дружба и заявки', x:50, y:100, rows:[
    ['int','friend_id','PK','Код записи дружбы'], ['int','users_id','FK','Инициатор'],
    ['string','status','','Статус'], ['int','friend_user_id','FK','Адресат']
  ]},
  { name:'chats', title:'Чаты', x:1310, y:100, rows:[
    ['int','id','PK','Код чата'], ['string','title','','Название'], ['boolean','is_group','','Групповой чат'],
    ['datetime','created_at','','Дата создания'], ['string','avatar_url','','Аватар *'], ['int','created_by','FK','Владелец *']
  ]},
  { name:'users_has_chats', title:'Участие в чатах', x:680, y:520, rows:[
    ['int','users_id','PK,FK','Участник'], ['int','chats_id','PK,FK','Чат']
  ]},
  { name:'wall', title:'Записи стены', x:50, y:580, rows:[
    ['int','idwall','PK','Код записи'], ['string','title','','Заголовок'], ['string','text','','Текст'],
    ['int','users_id','FK','Автор'], ['string','img_scr','','Изображение'], ['datetime','created_at','','Дата создания']
  ]},
  { name:'messeges', title:'Сообщения', x:1310, y:510, rows:[
    ['int','id','PK','Код сообщения'], ['string','text','','Текст'], ['datetime','created_at','','Дата создания'],
    ['int','from_id','FK','Автор'], ['int','chats_id','FK','Чат'], ['string','attachment_url','','Вложение'],
    ['string','attachment_name','','Имя файла *'], ['string','attachment_type','','Тип файла *'], ['int','attachment_size','','Размер файла *']
  ]},
  { name:'interactions', title:'Связь учебной декомпозиции ADE', x:680, y:875, rows:[
    ['int','message_id','PK,FK','Сообщение A'], ['int','wall_id','PK,FK','Запись стены D'], ['int','friend_id','PK,FK','Запись дружбы E']
  ]}
];
const escape = s => s.replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;').replaceAll('"','&quot;');
const width=440, height=e=>64+e.rows.length*28;
const pieces=[`<svg xmlns="http://www.w3.org/2000/svg" width="1800" height="1150" viewBox="0 0 1800 1150">
<defs><marker id="arrow" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto"><path d="M0 0 L8 4 L0 8" fill="none" stroke="#697da4" stroke-width="1.4"/></marker></defs>
<rect width="1800" height="1150" fill="#f7f9fd"/>
<style>text{font-family:Arial,sans-serif;fill:#263b60}.edge{fill:none;stroke:#697da4;stroke-width:2;marker-end:url(#arrow)}.label{font-size:13px;fill:#5b6e90}.attr{font-size:14px}.code{font-family:Consolas,monospace;font-size:12px;fill:#687b9c}</style>
<text x="50" y="40" font-size="25" font-weight="700">Логическая атрибутивная модель · Мессенджер</text>
<text x="50" y="67" font-size="14" fill="#687b9c">Семь сущностей ЛР №4 с уточнениями для работающего приложения ЛР №5</text>`];
const edge=(d,x,y,label)=>pieces.push(`<path class="edge" d="${d}"/><rect x="${x-6}" y="${y-15}" width="${label.length*7.5+12}" height="21" rx="4" fill="#f7f9fd"/><text class="label" x="${x}" y="${y}">${escape(label)}</text>`);
edge('M680 170 H490',512,158,'инициатор 1:N');
edge('M680 235 H490',512,223,'адресат 1:N');
edge('M1120 160 H1310',1150,147,'владелец 1:N');
edge('M900 444 V520',915,485,'пользователь 1:N');
edge('M1450 332 V460 H1070 V520',1160,447,'чат 1:N');
edge('M1120 360 H1190 V640 H1310',1200,627,'автор 1:N');
edge('M1570 332 V510',1585,430,'содержит 1:N');
edge('M680 330 H565 V680 H490',510,505,'автор 1:N');
edge('M490 770 H585 V940 H680',520,925,'стена 1:0..N');
edge('M1310 790 H1210 V970 H1120',1150,954,'сообщение 1:0..N');
edge('M80 276 H24 V1020 H680',65,1005,'запись дружбы 1:0..N');
for(const e of entities){
  pieces.push(`<g><rect x="${e.x}" y="${e.y}" width="${width}" height="${height(e)}" rx="12" fill="white" stroke="#c7d3e9" stroke-width="1.5"/>
  <path d="M${e.x+12} ${e.y} H${e.x+width-12} Q${e.x+width} ${e.y} ${e.x+width} ${e.y+12} V${e.y+54} H${e.x} V${e.y+12} Q${e.x} ${e.y} ${e.x+12} ${e.y}" fill="#e8eef9"/>
  <text x="${e.x+18}" y="${e.y+23}" font-size="16" font-weight="700">${escape(e.title)}</text><text class="code" x="${e.x+18}" y="${e.y+43}">${e.name}</text>`);
  e.rows.forEach((a,i)=>{
    const y=e.y+77+i*28;
    pieces.push(`<text class="attr" x="${e.x+16}" y="${y}"${a[2].includes('PK')?' font-weight="700"':''}>${escape(a[3])}</text><text class="code" x="${e.x+245}" y="${y}">${a[1]}${a[2]?' ['+a[2]+']':''}</text>`);
  });pieces.push('</g>');
}
pieces.push(`<text x="50" y="1080" font-size="14">PK — первичный ключ · FK — внешний ключ · UK — уникальный ключ · * — дополнительный атрибут для ЛР №5</text>
<text x="50" y="1105" font-size="14">Дружба: уникальна пара (инициатор, адресат); дружба с собой запрещена. Принятая дружба представлена двумя направленными строками.</text>
<text x="50" y="1130" font-size="14">interactions сохраняет исходные тройки ADE. Удаление их объекта удаляет связь; остальные объекты не удаляются.</text></svg>`);
fs.writeFileSync(path.join(root,'db/lab4/logical-model.svg'),pieces.join('\n'));
let mermaid='erDiagram\n';
for(const e of entities){mermaid+=`    ${e.name} {\n`;for(const a of e.rows){mermaid+=`        ${a[0]} ${a[1]} ${a[2]} "${a[3]}"\n`;}mermaid+='    }\n';}
mermaid+=`    users ||--o{ friends : initiates
    users ||--o{ friends : receives
    users ||--o{ chats : owns
    users ||--o{ users_has_chats : participates
    chats ||--o{ users_has_chats : includes
    users ||--o{ wall : writes
    users ||--o{ messeges : sends
    chats ||--o{ messeges : contains
    messeges ||--o{ interactions : A
    wall ||--o{ interactions : D
    friends ||--o{ interactions : E
`;
fs.writeFileSync(path.join(root,'db/lab4/logical-model.mmd'),mermaid);
console.log('Generated logical-model.svg and logical-model.mmd.');
