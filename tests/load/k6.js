import http from 'k6/http';
import {check, fail, sleep} from 'k6';
const base = __ENV.BASE_URL || 'http://api:8080';
export const options = {
  vus: 10, duration: '30s',
  thresholds: {
    checks: ['rate==1'], http_req_failed: ['rate<0.01'],
    'http_req_duration{op:read}': ['p(95)<500'],
    'http_req_duration{op:write}': ['p(95)<1000'],
    'http_req_duration{op:hot}': ['p(95)<1000'],
    'http_req_duration{op:batch}': ['p(95)<1500'],
  }
};
export function setup() {
  const token = http.post('http://keycloak:8080/realms/pricera/protocol/openid-connect/token',
    {client_id:'pricera-api',grant_type:'password',username:'admin',password:'admin'},{headers:{Host:'localhost:8088'}}).json('access_token');
  if (!token) fail('OIDC failed');
  const headers = {Authorization:'Bearer '+token,'Content-Type':'application/json'};
  const ids = [];
  for(let i=0;i<16;i++){
    const r=http.post(base+'/api/products',JSON.stringify({sku:'load-'+Date.now()+'-'+i,name:'load',basePrice:100,minPrice:50,stockQuantity:20}),{headers});
    if(r.status!==201) fail(r.body);
    ids.push(r.json('ID'));
  }
  return {headers,ids};
}
export default function({headers,ids}) {
  const path=base+'/api/products';
  const params=op=>({headers,tags:{op,name:op}});
  const r=http.get(path+'/'+ids[__ITER%ids.length],params('read'));
  check(r,{'product found':x=>x.status===200 && x.json('ID')===ids[__ITER%ids.length]});
  const hot=http.post(path+'/'+ids[0]+'/recalculate','{}',params('hot'));
  check(hot,{'hot price correct':x=>x.status===200 && Number(x.json('CurrentPrice'))===93});
  if(__ITER%5===0){
    const batch=http.post(path+'/batch',JSON.stringify({ids}),params('batch'));
    check(batch,{'batch complete':x=>x.status===200 && x.json().length===ids.length && x.json().every(i=>!i.Error)});
  }
  if (__ITER%10===0) {
    const sku='write-'+__VU+'-'+__ITER+'-'+Date.now();
    const created=http.post(path,JSON.stringify({sku,name:'write',basePrice:100,minPrice:50,stockQuantity:20}),params('create'));
    check(created,{'created':x=>x.status===201});
    const write=http.post(path+'/'+created.json('ID')+'/recalculate','{}',params('write'));
    check(write,{'price changed':x=>x.status===200 && x.json('Revision')===1 && Number(x.json('CurrentPrice'))===93});
  }
  sleep(0.1);
}
