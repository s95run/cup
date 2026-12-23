import { describe, expect, it } from "vitest";
import { createSSRApp, h } from "vue";
import { renderToString } from "vue/server-renderer";
import { createPinia } from "pinia";
import { createMemoryHistory, createRouter } from "vue-router";
import { useSession } from "../stores/session";
import UpcomingStage from "./UpcomingStage.vue";
import SeasonStandings from "./SeasonStandings.vue";

const stage = {
  id: 2, season_id: 1, stage_number: 2, event_code: "zil", event_name: "ЗИЛ",
  stage_date: "2026-06-06T00:00:00Z", registration_closes_at: "2026-06-05T15:00:00Z",
  status: "upcoming", timezone: "Europe/Moscow",
};
async function render(component: typeof UpcomingStage | typeof SeasonStandings, props: object, logged = true) {
  const pinia = createPinia();
  const router = createRouter({history:createMemoryHistory(), routes:[{path:"/:all(.*)",component}]});
  const app = createSSRApp({render:()=>h(component as object,props)}).use(pinia).use(router);
  const session = useSession(pinia);
  session.loaded = true;
  if (logged) session.user = {user_id:1,athlete_id:22,name:"Вера",role:"user"};
  return renderToString(app);
}
const team = {id: 7,name:"Бег",relation:"captain"};
const detail = {...stage,teams:[{team_id:7,members:[{athlete_id:22,name:"Вера"}]}]};
const data = {stage,detail,teams:[team],teamError:false,now:Date.parse("2026-06-04T10:00Z")};

describe("home components",()=>{
  it("links to the correct team and stage",async()=>{
    const page = await render(UpcomingStage,data);
    expect(page).toContain("Изменить состав");
    expect(page).toContain("/team?stage=2&amp;team=7");
    expect(page).toContain("18:00");
  });
  it("requires selection for multiple teams",async()=>{
    const page = await render(UpcomingStage,{...data,teams:[team,{...team,id:8}]});
    expect(page).toContain("Выберите команду");
    expect(page).not.toContain("Изменить состав");
  });
  it("shows a roster for a runner",async()=>{
    const page = await render(UpcomingStage,{...data,teams:[{...team,relation:"member"}]});
    expect(page).toContain("Посмотреть состав");
    expect(page).toContain("Вера");
  });
  it("sends a guest to login",async()=>{
    expect(await render(UpcomingStage,data,false)).toContain("/api/v1/auth/s95/login");
  });
  it("shows race day and closes the form",async()=>{
    const page = await render(UpcomingStage,{...data,now:Date.parse("2026-06-06T06:00Z")});
    expect(page).toContain("Старт сегодня");
    expect(page).toContain("Стартовый список");
  });
  it("keeps the real position outside top ten",async()=>{
    const rows = Array.from({length:12},(_,i)=>({place:i+1,team_id:i+1,name:"Team"+(i+1),slug:"t"+i}));
    const page = await render(SeasonStandings,{rows,ids:[12],min:2,finished:true});
    expect(page).toContain("Team12");
    expect(page).not.toContain("Team11");
    expect(page).toContain(">12</td>");
  });
});
