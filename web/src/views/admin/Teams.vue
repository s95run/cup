<script setup lang="ts">
import {computed,ref,onMounted,onUnmounted} from "vue";
import {storeToRefs} from "pinia";
import {useAdmin} from "../../stores/admin";
import {api,ApiError} from "../../api";
import type {AdminTeam,AthleteHit} from "../../types";
import {formatAthleteLabel} from "../../domain/format";
import PageList from "./PageList.vue";
const store=useAdmin();
const {locations}=storeToRefs(store);
const revision=ref(0),dialog=ref<HTMLDialogElement>();
const error=ref(""),notice=ref("");
onMounted(()=>store.loadLocations().catch(e=>error.value=String(e)));
onUnmounted(()=>clearTimeout(captainSearchTimer));
const teamFormOpen = ref(false);
const editingTeamID = ref(0);
const teamName = ref("");
const teamHome = ref("");
const teamClub = ref("");
const captainQuery = ref("");
const captainHits = ref<AthleteHit[]>([]);
const captainPick = ref<AthleteHit | null>(null);
let captainSearchTimer = 0;

const teamFormTitle = computed(() => (editingTeamID.value ? "Править команду" : "Новая команда"));

function resetTeamForm() {
  editingTeamID.value = 0;
  teamName.value = "";
  teamHome.value = locations.value[0]?.code_name ?? "";
  teamClub.value = "";
  captainQuery.value = "";
  captainHits.value = [];
  captainPick.value = null;
}

function openCreateTeam() {
  resetTeamForm();
  teamFormOpen.value = true;
  dialog.value?.showModal();
}

function openEditTeam(team: AdminTeam) {
  editingTeamID.value = team.id;
  teamName.value = team.name;
  teamHome.value = team.home_event_code;
  teamClub.value = team.club_name;
  captainQuery.value = team.captain_name || "";
  captainPick.value = {
    id: team.captain_athlete_id,
    code: 0,
    name: team.captain_name,
    gender: "",
    home_event_code: "",
    home_event_name: "",
    club_name: "",
    runs_count: 0,
    volunteering_count: 0,
    exp: 0,
    sig: "",
  };
  captainHits.value = [];
  teamFormOpen.value = true;
  dialog.value?.showModal();
}

function scheduleCaptainSearch() {
  captainPick.value=null;
  captainHits.value=[];
  window.clearTimeout(captainSearchTimer);
  captainSearchTimer = window.setTimeout(()=>searchCaptain().catch(e=>error.value=String(e)),250);
}

async function searchCaptain() {
  if (captainQuery.value.trim().length < 2) {
    captainHits.value = [];
    return;
  }
  const q=captainQuery.value;
  const payload = await api<{ athletes: AthleteHit[] }>(
    `/api/v1/athletes/search?q=${encodeURIComponent(captainQuery.value.trim())}`,
  );
  if(captainQuery.value!==q || captainPick.value)return;
  captainHits.value = payload.athletes ?? [];
}

function pickCaptain(hit: AthleteHit) {
  captainPick.value = hit;
  captainQuery.value = formatAthleteLabel(hit);
  captainHits.value = [];
}

async function saveTeam() {
  error.value = "";
  notice.value = "";
  if (!teamName.value.trim() || !teamHome.value || !captainPick.value) {
    error.value = "Укажите название, дом и капитана";
    return;
  }
  const body = {
    name: teamName.value.trim(),
    home_event_code: teamHome.value,
    club_name: teamClub.value.trim(),
    captain_athlete_id: captainPick.value.id,
    captain_name: captainPick.value.name,
  };
  try {
    if (editingTeamID.value) {
      await api(`/api/v1/admin/teams/${editingTeamID.value}`, {
        method: "PATCH",
        body: JSON.stringify(body),
      });
      notice.value = "Команда обновлена";
    } else {
      await api("/api/v1/admin/teams", {
        method: "POST",
        body: JSON.stringify(body),
      });
      notice.value = "Команда создана";
    }
    teamFormOpen.value = false;
    dialog.value?.close();
    resetTeamForm();
    revision.value++;
  } catch (err) {
    error.value = err instanceof Error ? err.message : "не удалось сохранить команду";
  }
}

async function deleteTeam(team: AdminTeam) {
  error.value = "";
  notice.value = "";
  if (!window.confirm(`Удалить команду «${team.name}»?`)) return;
  try {
    await api(`/api/v1/admin/teams/${team.id}`, { method: "DELETE" });
    notice.value = "Команда удалена";
    revision.value++;
  } catch (err) {
    if (err instanceof ApiError && err.status === 409) {
      error.value = err.message || "Нельзя удалить команду с заявками на этапы";
      return;
    }
    error.value = err instanceof Error ? err.message : "не удалось удалить команду";
  }
}

function locationName(code: string) {
  return locations.value.find((item) => item.code_name === code)?.name ?? code;
}
</script>
<template>
    <p v-if="error&&!teamFormOpen" role="alert">{{error}}</p>
    <p v-if="notice" role="status">{{notice}}</p>
    <section class="card space-y-3">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h2 class="text-lg">Команды</h2>
        <button class="btn btn-accent" type="button" @click="openCreateTeam">Добавить команду</button>
      </div>

      <dialog ref="dialog" class="ml-auto my-0 h-dvh max-h-none w-full sm:max-w-lg bg-surface text-ink p-5 backdrop:bg-black/40" @close="teamFormOpen=false;resetTeamForm()">
        <p v-if="error" role="alert">{{error}}</p>
      <form v-if="teamFormOpen" class="space-y-2 rounded border border-line p-3" @submit.prevent="saveTeam">
        <h3 class="font-medium">{{ teamFormTitle }}</h3>
        <div class="grid gap-2 sm:grid-cols-2">
          <input v-model="teamName" class="field" placeholder="Название" required />
          <select v-model="teamHome" class="field" required>
            <option v-for="location in locations" :key="location.code_name" :value="location.code_name">
              {{ location.name }}
            </option>
          </select>
          <input v-model="teamClub" class="field" placeholder="Клуб" />
          <div class="relative">
            <input
              v-model="captainQuery"
              class="field w-full"
              placeholder="Капитан — поиск атлета"
              autocomplete="off"
              @input="scheduleCaptainSearch"
            />
            <ul
              v-if="captainHits.length"
              class="absolute z-10 mt-1 max-h-48 w-full overflow-auto rounded border border-line bg-surface text-sm shadow"
            >
              <li v-for="hit in captainHits" :key="hit.id">
                <button type="button" class="block w-full px-3 py-2 text-left hover:bg-surface-elevated" @click="pickCaptain(hit)">
                  {{ formatAthleteLabel(hit) }}
                </button>
              </li>
            </ul>
          </div>
        </div>
        <div class="flex flex-wrap gap-2">
          <button class="btn btn-brand" type="submit">Сохранить</button>
          <button class="btn" type="button" @click="dialog?.close()">Отмена</button>
        </div>
      </form>
      </dialog>
      <!-- @vue-generic {AdminTeam} -->
      <PageList v-slot="{items:teams}" path="/api/v1/admin/teams" :revision="revision"
        placeholder="Команда, клуб или капитан" empty="Команды не найдены">

      <div class="overflow-x-auto">
        <table class="w-full text-left text-sm">
          <thead>
            <tr class="border-b border-line text-ink-muted">
              <th class="py-2 pr-3 font-medium">Название</th>
              <th class="py-2 pr-3 font-medium">Дом</th>
              <th class="py-2 pr-3 font-medium">Клуб</th>
              <th class="py-2 pr-3 font-medium">Капитан</th>
              <th class="py-2 font-medium"></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="team in teams" :key="team.id" class="border-b border-line/60">
              <td class="py-2 pr-3 font-medium">{{ team.name }}</td>
              <td class="py-2 pr-3">{{ locationName(team.home_event_code) }}</td>
              <td class="py-2 pr-3">{{ team.club_name || "—" }}</td>
              <td class="py-2 pr-3">{{ team.captain_name || "—" }}</td>
              <td class="py-2 whitespace-nowrap text-right">
                <button type="button" class="text-link mr-3" @click="openEditTeam(team)">Править</button>
                <button type="button" class="text-danger" @click="deleteTeam(team)">Удалить</button>
              </td>
            </tr>
            <tr v-if="!teams.length">
              <td colspan="5" class="py-3 text-ink-muted">Команд пока нет.</td>
            </tr>
          </tbody>
        </table>
      </div>
      </PageList>
    </section>
</template>
