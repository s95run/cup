<script setup lang="ts">
import {computed,ref,watch} from "vue";
import {useRoute,useRouter} from "vue-router";
import LoginPanel from "../../components/LoginPanel.vue";
import {api} from "../../api";
import {useSession} from "../../stores/session";
import {useAdmin,adminPath,type Calendar} from "../../stores/admin";
import {selectStage} from "../../domain/admin";

const session=useSession(), store=useAdmin(), route=useRoute(), router=useRouter();
const menu={calendar:"Календарь",registrations:"Заявки",protocols:"Протоколы",teams:"Команды",seasons:"Сезоны"};
const section=computed(()=>route.path.split("/")[2]);
const seasonal=computed(()=>!["teams","seasons"].includes(section.value));
const needsStage=computed(()=>seasonal.value && section.value!=="calendar");
const year=computed(()=>Number(route.query.year));
const id=computed(()=>Number(route.query.stage)||0);
const busy=ref(true),error=ref("");
const current=computed(()=>store.seasons.find(s=>s.year===year.value));
const selected=computed(()=>store.calendar.stages.find(s=>s.id===id.value));
let token=0;
function target(path:string){
  return {path:"/admin/"+path,query:{year:route.query.year,stage:route.query.stage}};
}
async function load(){
  const key=++token;
  if(session.user?.role!=="admin")return;
  busy.value=true;
  error.value="";
  try{
    if(section.value!=="teams")await store.loadSeasons();
    if(key!==token)return;
    const season=current.value??store.seasons.find(s=>s.year===new Date().getFullYear())??store.seasons[0];
    if(seasonal.value && season){
      const schedule=await api<Calendar>(adminPath+"/seasons/"+season.id+"/schedule");
      if(key!==token)return;
      store.calendar=schedule;
      const next=selectStage(schedule.stages,id.value);
      if(!current.value || (needsStage.value && next!==id.value))
        await router.replace({query:{...route.query,year:season.year,stage:next||undefined}});
    }
  }catch(e){if(token===key)error.value=String(e)}
  finally{if(token===key)busy.value=false}
}
watch([()=>session.user?.role,section,()=>route.query.year,()=>route.query.stage],load,{immediate:true});
function choose(e:Event,byYear=false){
  const value=(e.target as HTMLSelectElement).value;
  router.push({query:{year:byYear?value:year.value,stage:byYear?undefined:value}});
}
</script>
<template>
  <h1 class="text-xl sm:text-2xl">Администрирование</h1>
  <LoginPanel v-if="session.loaded&&!session.user"/>
  <p v-else-if="session.loaded&&session.user?.role!=='admin'">Нужна роль администратора.</p>
  <div v-else-if="session.user?.role==='admin'" class="admin space-y-5">
    <nav class="mt-4 flex gap-5 overflow-x-auto border-b border-line" aria-label="Администрирование">
      <router-link v-for="(label,path) in menu" :key="path" :to="target(path)" class="py-3 font-medium">{{label}}</router-link>
    </nav>
    <div v-if="seasonal && current" class="flex flex-wrap gap-3">
      <label>Сезон<select class="field" :value="year" @change="choose($event,true)">
        <option v-for="s in store.seasons" :key="s.id" :value="s.year">{{s.year}} · {{s.title}}{{s.published?'':' · черновик'}}</option>
      </select></label>
      <label v-if="needsStage && selected">Этап<select class="field" :value="id" @change="choose($event)">
        <option v-for="s in store.calendar.stages" :key="s.id" :value="s.id">{{s.stage_number}} · {{s.event_name}}</option>
      </select></label>
    </div>
    <p v-if="error" role="alert">{{error}} <button class="btn btn-brand" @click="load">Повторить</button></p>
    <p v-else-if="busy">Загрузка…</p>
    <router-link v-else-if="seasonal&&!current" to="/admin/seasons">Создать первый сезон →</router-link>
    <router-link v-else-if="needsStage&&!selected" :to="target('calendar')">Добавить этап →</router-link>
    <router-view v-else :key="[section,year,id].join('-')" />
  </div>
</template>
<style>
.admin .router-link-active {border-bottom:3px solid var(--color-accent);color:var(--color-ink)}
.admin button {cursor:pointer}
.admin button:disabled {opacity:.45;cursor:default}
.admin h2 {font-size:18px}
.admin label {display:block;min-width:0;font-size:14px}
.admin label .field {margin-top:5px}
.admin [role=alert] {color:var(--color-danger);overflow-wrap:anywhere}
.admin .bar {display:flex;flex-wrap:wrap;align-items:center;gap:12px}
.admin .bar h2 {margin-right:auto}
.admin .field {min-width:0}
.admin summary {cursor:pointer}
</style>
