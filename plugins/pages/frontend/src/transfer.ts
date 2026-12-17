import { resourceID } from "@milo-platform/plugin-ui/workspace";
import { checksum } from "./checksum.ts";
export const writeBytes=4096;
export function encode(bytes:Uint8Array){let binary="";for(const byte of bytes)binary+=String.fromCharCode(byte);return btoa(binary);}
// Documents, recovery and template settings share the bounded staged protocol.
export async function sendTransfer(mutate:(name:string,args:Record<string,unknown>)=>Promise<unknown>,header:Record<string,unknown>,bytes:Uint8Array<ArrayBuffer>,signal?:AbortSignal){
 const transfer=resourceID(),sha256=await checksum(bytes);signal?.throwIfAborted();
 try{
  await mutate("write-begin",{transfer,...header,size:bytes.length,sha256});
  for(let offset=0;offset<bytes.length;offset+=writeBytes){signal?.throwIfAborted();await mutate("write-chunk",{transfer,offset,data:encode(bytes.subarray(offset,offset+writeBytes))});}
  signal?.throwIfAborted();await mutate("write-commit",{transfer});return transfer;
 }catch(error){await mutate("write-cancel",{transfer}).catch(()=>{});throw error;}
}
