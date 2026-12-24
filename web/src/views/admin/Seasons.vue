<script setup lang="ts">
import {ref} from "vue";
import {api} from "../../api";
import {useAdmin,adminPath} from "../../stores/admin";
import type {Season} from "../../types";
const store=useAdmin(),form=ref<Season>(),error=ref(""),saving=ref(false);
function start(s?:Season){
  const year=Math.max(new Date().getFullYear(),...store.seasons.map(t=>t.year+1));
  form.value=s?{...s}:{id:0,title:"Кубок С95",year,slug:"",published:false,min_stages:2,scoring_mode:"dynamic_n"};
  error.value="";
}
async function save(){
  const s=form.value;
  if(!s||saving.value)return;
  saving.value=true;
  try{
    if(!s.id)s.slug="cup-"+s.year;
    await api(adminPath+"/seasons"+(s.id?"/"+s.id:""),{method:s.id?"PATCH":"POST",body:JSON.stringify(s)});
    await store.loadSeasons();
    form.value=undefined;
  }catch(e){error.value=String(e)}finally{saving.value=false}
}
</script>
<template>
  <section class="space-y-4">
    <div class="bar"><h2>Сезоны</h2><button class="btn btn-accent" @click="start()">Создать сезон</button></div>
    <form v-if="form" class="card space-y-4" @submit.prevent="save">
      <div class="grid gap-3 sm:grid-cols-2">
        <label>Год<input v-model.number="form.year" class="field" type="number" min="2000" max="9999" :disabled="!!form.id" required/></label>
        <label>Название<input v-model.trim="form.title" class="field" required/></label>
        <label>Минимум этапов для зачёта<input v-model.number="form.min_stages" class="field" type="number" min="1" required/></label>
        <label>Система подсчёта<select v-model="form.scoring_mode" class="field" :disabled="!!form.id">
          <option value="dynamic_n">По числу команд</option><option value="avg_time">По среднему времени</option>
        </select></label>
      </div>
      <label><input v-model="form.published" type="checkbox"/> Опубликовать сезон и открыть доступ к этапам</label>
      <p v-if="error" role="alert">{{error}}</p>
      <button class="btn btn-brand" :disabled="saving||!form.title">Сохранить</button>
      <button class="btn" type="button" @click="form=undefined">Отмена</button>
    </form>
    <div v-for="s in store.seasons" :key="s.id" class="bar border-b border-line pb-3">
      <router-link class="grow font-medium" :to="{path:'/admin/calendar',query:{year:s.year}}">{{s.title}} · {{s.year}}</router-link>
      <span>{{s.published?'Опубликован':'Черновик'}}</span>
      <button class="btn btn-ghost" @click="start(s)">Править</button>
    </div>
  </section>
</template>
