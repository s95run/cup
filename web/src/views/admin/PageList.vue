<script setup lang="ts" generic="T">
import {computed,watch,ref,shallowRef,onUnmounted} from "vue";
import {useRouter,useRoute} from "vue-router";
import {useAdmin} from "../../stores/admin";
import {api} from "../../api";
const props=defineProps<{path:string;revision:number;placeholder:string;empty:string;showAthletes?:boolean}>();
const store=useAdmin(),route=useRoute(),router=useRouter();
const result=shallowRef<{items:T[];total:number;athletes:number}>();
const q=ref(String(route.query.q||"")),error=ref("");
const page=computed(()=>Math.max(1,parseInt(String(route.query.page))||1));
const size=computed(()=>[50,100].includes(+String(route.query.size))?Number(route.query.size):25);
const pages=computed(()=>Math.max(1,Math.ceil((result.value?.total||0)/size.value)));
let timer=0,token=0;
function update(key:string,value:string|number){
  const query={...route.query,page:undefined,[key]:value||undefined};
  router.replace({query});
}
function search(){
  clearTimeout(timer);
  timer=window.setTimeout(()=>update("q",q.value.trim()),300);
}
onUnmounted(()=>{clearTimeout(timer);token++});
watch(()=>[route.fullPath,props.revision],async()=>{
  const seq=++token;
  q.value=String(route.query.q||"");
  const params=new URLSearchParams({page:String(page.value),size:String(size.value),q:q.value,home:String(route.query.home||"")});
  result.value=undefined;error.value="";
  try{
    const rows=await api<{items:T[];total:number;athletes:number}>(props.path+"?"+params);
    if(seq!==token)return;
    result.value=rows;
    if(page.value>pages.value)update("page",pages.value);
  }catch(e){if(token===seq)error.value=String(e)}
},{immediate:true});
</script>
<template>
  <div class="space-y-4">
    <div class="grid gap-2 sm:grid-cols-[1fr_240px_100px]">
      <input v-model="q" type="search" class="field" :placeholder="placeholder" aria-label="Поиск" @input="search"/>
      <select class="field" :value="route.query.home||''" aria-label="Домашняя локация"
        @change="update('home',($event.target as HTMLSelectElement).value)">
        <option value="">Все локации</option>
        <option v-for="l in store.locations" :key="l.code_name" :value="l.code_name">{{l.name}}</option>
      </select>
      <select class="field" :value="size" aria-label="На странице" @change="update('size',($event.target as HTMLSelectElement).value)">
        <option v-for="n in [25,50,100]" :key="n" :value="n">По {{n}}</option>
      </select>
    </div>
    <p v-if="error" role="alert">{{error}}</p>
    <p v-else-if="!result">Загрузка…</p>
    <p v-else-if="!result.total">{{empty}}</p>
    <template v-else>
      <p class="text-sm text-ink-muted">Команд · {{result.total}} <span v-if="showAthletes"> / Атлетов · {{result.athletes}}</span></p>
      <slot :items="result.items"/>
      <div v-if="pages>1" class="bar">
        <button class="btn btn-ghost" :disabled="page===1" @click="update('page',page-1)">Назад</button>
        {{page}} / {{pages}}
        <button class="btn btn-ghost" :disabled="page>=pages" @click="update('page',page+1)">Далее</button>
      </div>
    </template>
  </div>
</template>
