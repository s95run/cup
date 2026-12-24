import {defineStore} from "pinia";
import {ref} from "vue";
import {api} from "../api";
import type {Location,Season,StageSummary} from "../types";

export type Stage = StageSummary & {locked:boolean;registrations:number;activity_updated_at?:string};
export type Calendar = {version:number;stages:Stage[]};
export const adminPath="/api/v1/admin";
export const useAdmin=defineStore("admin",()=>{
  const locations=ref<Location[]>([]);
  const seasons=ref<Season[]>([]);
  const calendar=ref<Calendar>({version:0,stages:[]});
  async function loadSeasons(){
    seasons.value=await api<Season[]>("/api/v1/seasons?all=1");
  }
  async function loadLocations(){
    if(!locations.value.length) locations.value=await api<Location[]>("/api/v1/locations");
  }
  return {locations,seasons,calendar,loadSeasons,loadLocations};
});
