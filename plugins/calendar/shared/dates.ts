export function civilDay(date:Date){
    return Date.UTC(date.getFullYear(),date.getMonth(),date.getDate())/1000;
}
export function localDay(date:Date){return new Date(date.getFullYear(),date.getMonth(),date.getDate());}
export function shiftDay(date:Date,days:number){return new Date(date.getFullYear(),date.getMonth(),date.getDate()+days);}
export function weekWindow(date:Date){
    const end=shiftDay(date,7);
    return {start:localDay(date).getTime()/1000,end:end.getTime()/1000,dateStart:civilDay(date),dateEnd:civilDay(end)};
}
export function dateInput(date:Date){
    const two=(n:number)=>String(n).padStart(2,"0");
    return date.getFullYear()+"-"+two(date.getMonth()+1)+"-"+two(date.getDate());
}
export function dateTimeInput(date:Date){return dateInput(date)+"T"+String(date.getHours()).padStart(2,"0")+":"+String(date.getMinutes()).padStart(2,"0");}
export function parseDate(value:string,allDay:boolean){
    if(allDay){
        if(!/^\d{4}-\d{2}-\d{2}$/.test(value))return NaN;
        const ms=Date.parse(value+"T00:00:00Z");
        return Number.isFinite(ms)&&new Date(ms).toISOString().slice(0,10)===value?ms/1000:NaN;
    }
    const date=new Date(value);
    return Number.isFinite(date.getTime())&&dateTimeInput(date)===value?date.getTime()/1000:NaN;
}
