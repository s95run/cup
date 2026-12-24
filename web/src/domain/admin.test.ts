import { expect,it } from "vitest";
import {swap,selectStage} from "./admin";
const rows=[{id:1,locked:true,stage_date:"2027-01-03"},{id:2,locked:false,stage_date:"2027-05-01"},
  {id:3,locked:false,stage_date:"2027-07-10"}];
it("swaps dates, preserving identity",()=>{
 expect(swap(rows,1,1).map(s=>s.id)).toEqual([1,3,2]);
 expect(swap(rows,1,1)[1].stage_date).toBe("2027-05-01");
 expect(rows[1].id).toBe(2);
 expect(swap(rows,1,-1)).toEqual(rows);
});
it("keeps explicit stage or selects nearest unlocked",()=>{
 expect(selectStage(rows,3)).toBe(3);
 expect(selectStage(rows,77)).toBe(2);
 expect(selectStage([],1)).toBe(0);
});
