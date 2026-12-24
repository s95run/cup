<script setup lang="ts">
import {computed,onMounted,ref,nextTick} from "vue";
import {useRoute} from "vue-router";
import {adminPath,useAdmin} from "../../stores/admin";
import {formatAvgDS} from "../../domain/format";
import {api} from "../../api";
import type {TeamResult,StageDetail} from "../../types";
import PageList from "./PageList.vue";

type Row=TeamResult & {captain_name:string;submitted_at:string;size:number};
const store=useAdmin(),route=useRoute();
const stage=store.calendar.stages.find(s=>s.id===Number(route.query.stage))!;
const protocols=route.path.endsWith("protocols");
const path=adminPath+"/stages/"+stage.id;
const error=ref(""),notice=ref(""),revision=ref(0),busy=ref(false);
const preset="Единая форма команды";
const points=ref(1),reason=ref(preset),custom=ref(""),target=ref<Row>();
const explanation=computed(()=>reason.value===preset?preset:custom.value.trim());
const timestamp=ref(stage.activity_updated_at);
const home=(code:string)=>store.locations.find(l=>l.code_name===code)?.name||code;
onMounted(()=>store.loadLocations().catch(e=>error.value=String(e)));
const awardForm=ref<HTMLElement>();
async function edit(row:Row){
  points.value=1;reason.value=preset;custom.value="";
  target.value=row;
  await nextTick();
  awardForm.value?.scrollIntoView({block:"nearest"});
}
async function run(url:string,msg:string,method="POST",body?:object){
  if(busy.value)return;
  busy.value=true;
  notice.value=error.value="";
  try{
    const res=await api<StageDetail|undefined>(adminPath+url,{method,body:body?JSON.stringify(body):undefined});
    if(res?.status)stage.status=res.status;
    target.value=undefined;
    revision.value++;
    notice.value=msg;
    if(url.endsWith("/sync")){
      const c=await api<typeof store.calendar>(adminPath+"/seasons/"+stage.season_id+"/schedule");
      timestamp.value=c.stages.find(s=>s.id===stage.id)?.activity_updated_at;
    }
  }catch(e){error.value=String(e)}finally{busy.value=false}
}
function remove(id:number){
  if(confirm("Удалить начисление?"))void run("/bonuses/"+id,"Начисление удалено","DELETE");
}
function award(){
  if(!target.value||explanation.value.length<3)return;
  void run("/registrations/"+target.value.registration_id+"/bonuses","Баллы начислены","POST",
    {points:points.value,reason:explanation.value});
}
</script>
<template>
  <section class="space-y-4">
    <div class="bar">
      <h2>{{protocols?'Протокол':'Заявки'}} · {{stage.event_name}}</h2>
      <button v-if="protocols" class="btn btn-brand" :disabled="busy" @click="run('/stages/'+stage.id+'/sync','Синхронизация выполнена')">
        Синхронизировать протокол
      </button>
    </div>
    <p v-if="protocols">{{stage.status==='completed'?'Протокол опубликован':'Ожидается протокол'}}
      <span v-if="timestamp"> · Обновлён в С95 {{new Date(timestamp).toLocaleString('ru-RU')}}</span>
    </p>
    <p v-if="error" role="alert">{{error}}</p>
    <p v-if="notice" role="status">{{notice}}</p>
    <form ref="awardForm" v-if="target" class="card space-y-3" @submit.prevent="award">
      <strong>Дополнительные баллы · {{target.name}}</strong>
      <div class="grid gap-3 sm:grid-cols-[120px_1fr]">
        <label>Баллы<input v-model.number="points" class="field" type="number" min="1" max="20" required/></label>
        <label>Обоснование<select v-model="reason" class="field">
          <option>{{preset}}</option><option value="other">Другое</option>
        </select></label>
      </div>
      <input v-if="reason!==preset" v-model="custom" class="field" placeholder="За что начислены баллы" minlength="3" required/>
      <button class="btn btn-brand" :disabled="busy||explanation.length<3">Начислить</button>
      <button type="button" class="btn" @click="target=undefined">Отмена</button>
    </form>
    <!-- @vue-generic {Row} -->
    <PageList v-slot="{items}" :path="path+(protocols?'/protocol':'/registrations')" :revision="revision"
      placeholder="Команда, клуб, капитан или участник" empty="Заявки не найдены" show-athletes>
      <div class="data-table-shell">
        <table class="data-table">
          <thead><tr>
            <th v-if="protocols">Место</th><th>Команда</th>
            <template v-if="protocols"><th>Среднее</th><th>База</th><th>Доп.</th><th>Итого</th><th>Начисления</th></template>
            <template v-else><th>Капитан</th><th>Дом</th><th>Состав</th><th>Дата заявки</th></template>
          </tr></thead>
          <tbody>
            <tr v-for="r in items" :key="r.registration_id">
              <td v-if="protocols">{{r.disqualified?'DSQ':r.rank??'—'}}</td>
              <td>
                <router-link :to="'/teams/'+r.slug">{{r.name}}</router-link>
                <details v-if="!protocols"><summary>Участники</summary>
                  <p v-for="m in r.members" :key="m.athlete_id" class="min-w-48 py-1">
                    <a :href="'https://s95.ru/athletes/'+m.athlete_id" rel="noopener" target="_blank">{{m.name}}</a> · {{m.home_event}}
                  </p>
                </details>
              </td>
              <template v-if="protocols">
                <td>{{formatAvgDS(r.avg_time_ds)}}</td><td>{{r.base_points}}</td>
                <td>{{r.bonuses.reduce((sum,b)=>sum+b.points,0)}}</td><td>{{r.total_points}}</td>
                <td>
                  <button class="text-link whitespace-nowrap" @click="edit(r)">+ Баллы</button>
                  <details v-if="r.bonuses.length"><summary>История</summary>
                    <p v-for="b in r.bonuses" :key="b.id">+{{b.points}} · {{b.reason}}
                      <button class="text-danger" :disabled="busy" @click="remove(b.id)">Удалить</button>
                    </p>
                  </details>
                </td>
              </template>
              <template v-else>
                <td>{{r.captain_name}}</td><td>{{home(r.home_event_code)}}</td><td>{{r.size}}/5</td>
                <td>{{new Date(r.submitted_at).toLocaleDateString('ru-RU')}}</td>
              </template>
            </tr>
          </tbody>
        </table>
      </div>
    </PageList>
  </section>
</template>
