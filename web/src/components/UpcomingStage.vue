<script setup lang="ts">
import { computed, ref } from "vue";
import { useSession } from "../stores/session";
import { localDay, stageAction, rememberStage } from "../domain/home";
import type { StageSummary, StageDetail, MyTeam } from "../types";

const props = defineProps<{
  stage: StageSummary;
  detail?: StageDetail | null;
  teams?: MyTeam[];
  teamError: boolean;
  now: number;
}>();
defineEmits(["retry"]);
const session = useSession();
const selection = ref(0);
const team = computed(() => props.teams?.find(t => t.id === selection.value) ??
  (props.teams?.length === 1 ? props.teams[0] : undefined));
const entry = computed(() => props.detail?.teams.find(t => t.team_id === team.value?.id));
const included = computed(() => entry.value?.members.some(m => m.athlete_id === session.user?.athlete_id));
const action = computed(() => stageAction(props.stage,props.now,!!session.user,
  team.value?.relation,!!entry.value,included.value));
const labels = {
  list:"Стартовый список", login:"Зарегистрировать команду", create:"Создать команду",
  register:"Заявить команду", edit:"Изменить состав", roster:"Посмотреть состав", team:"Моя команда",
};
const destination = computed(() => {
  if (action.value === "list") return "/stages/"+props.stage.id;
  if (action.value === "team") return "/teams/"+team.value?.slug;
  return {path:"/team",query:{stage:props.stage.id,team:team.value?.id,action:action.value}};
});
const date = computed(() => new Intl.DateTimeFormat("ru", {
  weekday:"long", day:"numeric", month:"long", timeZone:"UTC",
}).format(new Date(props.stage.stage_date)));
const deadline = computed(() => new Intl.DateTimeFormat("ru", {
  day:"numeric", month:"long", hour:"2-digit", minute:"2-digit",
  timeZone: props.stage.timezone || "Europe/Moscow", timeZoneName:"short",
}).format(new Date(props.stage.registration_closes_at)));
</script>

<template>
  <article>
    <p class="eyebrow text-accent">
      {{ localDay(stage,now)===stage.stage_date.slice(0,10) ? 'Старт сегодня' : 'Следующий старт' }} · Этап {{ stage.stage_number }}
    </p>
    <h2 class="my-3 text-2xl sm:text-4xl">
      <router-link :to="'/stages/'+stage.id" class="text-ink">{{ stage.event_name || stage.event_code }}</router-link>
    </h2>
    <p class="first-letter:uppercase font-semibold">{{ date }}</p>
    <p class="mt-2">{{ action==='list' ? 'Регистрация закрыта' : 'Заявки до '+deadline }}</p>
    <p v-if="detail" class="text-sm text-ink-muted">Заявлено команд · {{ detail.teams.length }}</p>
    <div class="mt-4" aria-live="polite">
      <router-link v-if="action==='list'" :to="destination" class="btn btn-accent">{{ labels.list }}</router-link>
      <button v-else-if="detail===null || teamError" @click="$emit('retry')">Не удалось проверить заявки. Повторить</button>
      <p v-else-if="!session.loaded || !detail || (session.user && !teams)">Проверяем заявки…</p>
      <a v-else-if="!session.user" class="btn btn-accent" href="/api/v1/auth/s95/login" @click="rememberStage(stage.id)">
        {{ labels.login }}
      </a>
      <template v-else>
        <select v-if="teams && teams.length>1" v-model.number="selection" class="field mb-2" aria-label="Команда">
          <option :value="0">Выберите команду</option>
          <option v-for="t in teams" :key="t.id" :value="t.id">{{ t.name }}</option>
        </select>
        <template v-if="team || !teams?.length">
          <p v-if="team" class="mb-3 font-semibold text-accent">
            {{ team.name }} · {{ !entry ? 'нет заявки' : included ? 'вы в составе' :
              team.relation==='captain' ? 'заявка принята' : 'вы вне заявки' }}
          </p>
          <details v-if="action==='roster'">
            <summary class="cursor-pointer font-semibold">{{ labels.roster }}</summary>
            <p v-for="m in entry?.members" :key="m.athlete_id">{{ m.name }}</p>
          </details>
          <router-link v-else :to="destination" class="btn btn-accent">{{ labels[action] }}</router-link>
        </template>
      </template>
    </div>
  </article>
</template>
