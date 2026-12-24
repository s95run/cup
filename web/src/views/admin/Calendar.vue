<script setup lang="ts">
import {computed,ref} from "vue";
import {useRoute,onBeforeRouteLeave,onBeforeRouteUpdate} from "vue-router";
import {api,ApiError} from "../../api";
import {swap} from "../../domain/admin";
import {useAdmin,adminPath,type Stage,type Calendar} from "../../stores/admin";
const store=useAdmin(),route=useRoute();
const season=store.seasons.find(s=>s.year===Number(route.query.year))!;
const path=adminPath+"/seasons/"+season.id+"/schedule";
const edit=ref(false),preview=ref(false),busy=ref(false);
const draft=ref<Stage[]>([]),code=ref(""),date=ref(""),error=ref(""),notice=ref("");
const rows=computed(()=>edit.value?draft.value:store.calendar.stages);
function original(s:Stage){return store.calendar.stages.find(t=>t.id===s.id)}
function changed(s:Stage){return s.stage_date!==original(s)?.stage_date || s.stage_number!==original(s)?.stage_number}
const changes=computed(()=>rows.value.filter(changed));
const invalid=computed(()=>rows.value.some(s=>!s.stage_date)||new Set(rows.value.map(s=>s.stage_date)).size!==rows.value.length);
const guard=()=>!busy.value && (!changes.value.length||confirm("Отменить несохранённые изменения календаря?"));
onBeforeRouteLeave(guard);
onBeforeRouteUpdate(guard);
async function begin(){
  draft.value=store.calendar.stages.map(s=>({...s}));
  edit.value=true;
  notice.value=error.value="";
  try{await store.loadLocations()}catch(e){error.value=String(e)}
}
function cancel(){
  edit.value=preview.value=false;
  date.value=code.value=error.value="";
}
function order(){
  draft.value.sort((a,b)=>a.stage_date.localeCompare(b.stage_date));
  draft.value.forEach((s,i)=>s.stage_number=i+1);
}
function add(){
  const l=store.locations.find(l=>l.code_name===code.value);
  if(!l||!date.value)return;
  draft.value.push({id:0,season_id:season.id,stage_number:0,event_name:l.name,event_code:l.code_name,
    stage_date:date.value,timezone:l.timezone,locked:false,registrations:0,status:"upcoming",registration_closes_at:""});
  order();
}
function day(value:string){
  return new Date(value).toLocaleDateString("ru-RU",{timeZone:"UTC"});
}
function deadline(s:Stage){
  return new Date(s.registration_closes_at).toLocaleString("ru-RU",{day:"numeric",month:"short",
    hour:"2-digit",minute:"2-digit",timeZone:s.timezone,timeZoneName:"short"});
}
async function submit(){
  if(busy.value||invalid.value)return;
  busy.value=true;
  error.value="";
  const body={version:store.calendar.version,stages:draft.value.map(({id,event_code,stage_date})=>({id,event_code,stage_date}))};
  try{
    const c=await api<Calendar>(path+(preview.value?"":"/preview"),{
      method:preview.value?"PUT":"POST",body:JSON.stringify(body)});
    if(preview.value){store.calendar=c;cancel();notice.value="Календарь сохранён"}
    else{draft.value=c.stages;preview.value=true}
  }catch(e){
    error.value=e instanceof ApiError&&e.status===409?"Календарь уже изменён. Обновите страницу и повторите правки.":String(e);
  }finally{busy.value=false}
}
</script>
<template>
  <section class="space-y-4">
    <div class="bar">
      <h2>{{preview?'Проверка изменений':'Календарь этапов'}}</h2>
      <button v-if="!edit" class="btn btn-brand" @click="begin">{{rows.length?'Редактировать':'Добавить этап'}}</button>
    </div>
    <p v-if="notice" role="status">{{notice}}</p>
    <p v-if="edit&&!preview" class="text-sm text-ink-muted">Номер определяется датой старта. Стрелки меняют даты двух соседних этапов.</p>
    <fieldset :disabled="busy">
      <article v-for="(s,i) in rows" :key="s.id" class="stage-row border-t border-line py-4 px-2"
        :class="{'bg-accent-subtle':changed(s)}">
        <b>{{s.stage_number}}</b>
        <div class="min-w-0 break-words"><strong>{{s.event_name||s.event_code}}</strong>
          <div class="text-sm text-ink-muted">Заявок · {{s.registrations}} {{s.locked?' · Изменения закрыты':''}}</div>
        </div>
        <label v-if="edit&&!preview&&!s.locked">Дата старта
          <input type="date" class="field" :value="s.stage_date" @change="s.stage_date=($event.target as HTMLInputElement).value;order()"/>
        </label>
        <div v-else>{{day(s.stage_date)}}</div>
        <div class="text-sm deadline">
          <div v-if="changed(s)&&original(s)" class="text-accent">Было · {{day(original(s)!.stage_date)}}</div>
          <span v-if="s.locked">{{s.status==='completed'?'Завершён':'Ожидается протокол'}}</span>
          <span v-else-if="edit&&!preview&&changed(s)">Новый срок при проверке</span>
          <span v-else>Заявки до {{deadline(s)}}</span>
        </div>
        <div v-if="edit&&!preview&&!s.locked" class="flex gap-2">
          <button v-for="step in [-1,1]" :key="step" class="btn btn-ghost" :aria-label="step<0?'Раньше':'Позже'"
            :disabled="!rows[i+step]||rows[i+step].locked" @click="draft=swap(draft,i,step);order()">{{step<0?'↑':'↓'}}</button>
          <button v-if="!s.id" class="btn" @click="draft.splice(i,1);order()">Убрать</button>
        </div>
        <div v-if="!edit" class="bar text-sm">
          <router-link :to="{path:'/admin/registrations',query:{year:season.year,stage:s.id}}">Заявки</router-link>
          <router-link :to="{path:'/admin/protocols',query:{year:season.year,stage:s.id}}">Протокол</router-link>
        </div>
      </article>
      <form v-if="edit&&!preview&&!rows.some(s=>!s.id)" class="bar py-3" @submit.prevent="add">
        <select v-model="code" aria-label="Локация" class="field sm:max-w-xs" required>
          <option value="">Локация нового этапа</option>
          <option v-for="l in store.locations.filter(l=>l.active)" :key="l.code_name" :value="l.code_name">{{l.name}}</option>
        </select>
        <input v-model="date" class="field sm:max-w-44" aria-label="Новая дата" type="date" required/>
        <button class="btn btn-brand">Добавить в календарь</button>
      </form>
    </fieldset>
    <div v-if="preview" class="card space-y-2">
      <b>Заявки остаются за локациями. Затронуто заявок — {{changes.reduce((n,s)=>n+s.registrations,0)}}.</b>
      <p v-for="s in changes" :key="s.id">{{s.event_name}} · {{original(s)?deadline(original(s)!):'Новый этап'}} → {{deadline(s)}}
        <strong v-if="s.status==='registration_closed'" class="text-danger"> · Приём заявок будет закрыт</strong>
        <strong v-else-if="original(s)?.status==='registration_closed'"> · Приём заявок возобновится</strong>
      </p>
    </div>
    <p v-if="invalid" role="alert">Укажите разные даты для всех этапов.</p>
    <p v-if="error" role="alert">{{error}}</p>
    <div v-if="edit" class="bar">
      <button class="btn btn-accent" :disabled="busy||invalid||!changes.length" @click="submit">
        {{preview?'Сохранить календарь':'Проверить изменения'}}
      </button>
      <button v-if="preview" class="btn" :disabled="busy" @click="preview=false">К редактированию</button>
      <button class="btn" :disabled="busy" @click="cancel">Отменить</button>
    </div>
  </section>
</template>

<style scoped>
.stage-row {
  display:grid;
  align-items:center;
  gap:12px;
  grid-template-columns:24px minmax(0,1fr) 175px 200px 176px;
}
@media (max-width:860px) {
  .stage-row { grid-template-columns:24px minmax(0,1fr);gap:10px; }
  .stage-row > :nth-child(n+3) {grid-column:2}
  .stage-row label {max-width:200px}
}
</style>
