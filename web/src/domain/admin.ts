type Item = {id:number;locked:boolean;stage_date:string};
export function swap<T extends Item>(items:T[],i:number,step:number){
  const next=items.map(s=>({...s}));
  const a=next[i], b=next[i+step];
  if(a && b && !a.locked && !b.locked){
    [a.stage_date,b.stage_date]=[b.stage_date,a.stage_date];
    [next[i],next[i+step]]=[b,a];
  }
  return next;
}
export function selectStage(items:Item[],id:number){
  return (items.find(s=>s.id===id) ?? items.find(s=>!s.locked) ?? items.at(-1))?.id ?? 0;
}
