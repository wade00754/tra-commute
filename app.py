import os, json, time, threading, itertools, re
from datetime import datetime, timezone, timedelta, date
from urllib.request import Request, urlopen
from urllib.parse import urlencode, urlsplit, parse_qs
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from html import escape
from pathlib import Path

TZ = timezone(timedelta(hours=8))
A,B,H,C,T,K = '北新竹 內壢 新竹 中壢 桃園 北湖'.split()
stations = {A,B,H,C,T,K}
demo = os.getenv('DEMO') == '1'
lock = threading.Lock()
cache = {}
token, expiry = '', 0

def request(path, data=None, auth=None):
    headers = {'Authorization':'Bearer '+auth} if auth else {}
    with urlopen(Request('https://tdx.transportdata.tw/'+path, data, headers), timeout=25) as r:
        return json.load(r)

def minutes(s):
    h,m = map(int,s.split(':')[:2])
    return h*60+m

def parse(data):
    trains = []
    for row in data['TrainTimetables']:
        info = row.get('TrainInfo') or row.get('DailyTrainInfo') or row
        typ = info['TrainTypeName']['Zh_tw']
        if not re.search('自強|區間|普悠瑪|太魯閣',typ): continue
        stops = {}
        prev = offset = 0
        for s in sorted(row['StopTimes'],key=lambda x:int(x['StopSequence'])):
            name = s['StationName']['Zh_tw']
            arr = minutes(s.get('ArrivalTime') or s['DepartureTime'])+offset
            if arr < prev:
                offset += 1440
                arr += 1440
            dep = minutes(s.get('DepartureTime') or s['ArrivalTime'])+offset
            if dep < arr:
                offset += 1440
                dep += 1440
            prev = dep
            if name in stations: stops[name]=(arr,dep)
        if len(stops)>1: trains.append((escape(str(info['TrainNo'])),escape(typ),stops))
    if not trains: raise ValueError('無法辨識時刻表')
    return trains

def daily(day):
    global token,expiry
    with lock:
        now=time.time()
        if day in cache and now-cache[day][0]<3600: return cache[day][1]
        if now>=expiry:
            body=urlencode(dict(grant_type='client_credentials',client_id=os.environ['TDX_CLIENT_ID'],
                                client_secret=os.environ['TDX_CLIENT_SECRET'])).encode()
            obj=request('auth/realms/TDXConnect/protocol/openid-connect/token',body)
            token,expiry=obj['access_token'],now+int(obj['expires_in'])-60
        data=request(f'api/basic/v3/Rail/TRA/DailyTrainTimetable/TrainDate/{day}?$format=JSON',auth=token)
        result=parse(data)
        cache[day]=(now,result)
        if len(cache)>12: del cache[min(cache)]
        return result

def sample(a,b,start):
    h,c=(H,C) if a==A else (T,H)
    t=T if a==A else C
    def ride(n,x,y,d,e,kind='區間'):
        return ('D'+str(n),kind,{x:(start+d,)*2,y:(start+e,)*2})
    return [ride(1,a,h,4,10),ride(2,h,c,17,40,'自強'),ride(3,c,b,46,52),
            ride(4,h,t,16,49,'自強'),ride(5,t,b,56,65),ride(6,a,K,11,34),
            ride(7,K,b,41,68),ride(8,a,b,32,86),ride(9,a,b,70,123,'區間快')]

def search(trains,a,b,start,gap):
    edges={}
    for no,kind,stops in trains:
        for x,y in itertools.permutations(stops,2):
            d,e=stops[x][1],stops[y][0]
            if start<=d<e<=start+360:
                edges.setdefault((x,y),[]).append(dict(x=x,y=y,d=d,e=e,no=no,kind=kind))
    results=[]
    def walk(x,paths,seen):
        for y in sorted(stations-seen):
            if len(seen)==4 and y!=b: continue
            next_paths=[]
            for r in edges.get((x,y),[]):
                # For the same next train, prefer the latest feasible first departure.
                prev=next((p for p in paths if not p or
                           (r['d']>=p[-1]['e']+gap and r['no']!=p[-1]['no'])),None)
                if prev is not None: next_paths.append(prev+[r])
            if not next_paths: continue
            next_paths.sort(key=lambda p:(-p[0]['d'],p[-1]['e']))
            if y==b:
                next_paths.sort(key=lambda p:p[-1]['e'])
                results.extend(next_paths[:3 if x==a else 1])
            else:
                walk(y,next_paths,seen|{y})
    walk(a,[[]],{a})
    results.sort(key=lambda p:(p[-1]['e'],len(p),-p[0]['d']))
    return results

class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        url=urlsplit(self.path)
        status=200
        mime='application/json'
        if url.path=='/health': body=b'{"ok":true}'
        elif url.path=='/':
            mime='text/html'
            body=Path('index.html').read_bytes()
        elif url.path=='/api':
            try:
                q={k:v[0] for k,v in parse_qs(url.query).items()}
                today=datetime.now(TZ).date()
                day=date.fromisoformat(q['date'])
                start=minutes(q['time'])
                gap=int(q['gap'])
                if not today<=day<=today+timedelta(days=7) or not 0<=start<1440 or not 1<=gap<=30: raise ValueError
                a,b=(B,A) if q.get('rev')=='1' else (A,B)
            except (KeyError,ValueError):
                return self.send_error(400)
            try:
                if demo: trains=sample(a,b,start)
                else:
                    trains=list(daily(day))
                    if start>=1080:
                        for n,k,s in daily(day+timedelta(days=1)):
                            trains.append((n,k,{x:(d+1440,e+1440) for x,(d,e) in s.items()}))
                obj=dict(demo=demo,routes=search(trains,a,b,start,gap))
            except Exception as exc:
                print(type(exc).__name__,getattr(exc,'code',''),flush=True)
                status=503
                obj=dict(error='無法取得 TDX 班表，請確認金鑰、API 額度與日期後再試。')
            body=json.dumps(obj).encode()
        else: return self.send_error(404)
        self.send_response(status)
        self.send_header('Content-Type',mime+'; charset=UTF-8')
        self.send_header('Cache-Control','no-store')
        self.end_headers()
        self.wfile.write(body)

if __name__=='__main__':
    ThreadingHTTPServer(('',8080),Handler).serve_forever()
