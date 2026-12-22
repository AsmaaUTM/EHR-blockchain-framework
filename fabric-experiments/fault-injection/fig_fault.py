import glob,csv,statistics as st, numpy as np, matplotlib; matplotlib.use('Agg'); import matplotlib.pyplot as plt
plt.rcParams.update({'font.size':9,'axes.spines.top':False,'axes.spines.right':False})
B=2; T=np.arange(-20,60,B)
def load(cfg):
  thr=[];lat=[]
  for d in sorted(glob.glob(f'{cfg}/run*')):
    ev={x['event']:int(x['epoch_ms']) for x in csv.DictReader(open(d+'/fault-events.csv'))}; k=ev['kill']
    ok=[x for f in glob.glob(d+'/txlogs/R2_*.csv') for x in csv.DictReader(open(f)) if x['status']=='ok']
    e=np.array([(int(x['endMs'])-k)/1000 for x in ok]); s=np.array([(int(x['startMs'])-k)/1000 for x in ok]); l=np.array([int(x['latencyMs'])/1000 for x in ok])
    thr.append([((e>=t)&(e<t+B)).sum()/B for t in T])
    lat.append([np.median(l[(s>=t)&(s<t+B)]) if ((s>=t)&(s<t+B)).any() else np.nan for t in T])
  return np.mean(thr,0), np.nanmean(lat,0)
fig,(a1,a2)=plt.subplots(2,1,figsize=(7,4.6),sharex=True)
for cfg,name,c in [('R4-fault','Raft (R4)','#888888'),('E-fault','SmartBFT (E)','#1f5fbf')]:
  th,la=load(cfg); x=T+B/2
  a1.plot(x,th,color=c,lw=1.8,label=name); a2.plot(x,la,color=c,lw=1.8,label=name)
for a in (a1,a2):
  a.axvline(0,color='#c0392b',lw=1,ls='--'); a.axvline(30.6,color='#555',lw=1,ls=':')
a1.text(0.8,650,'leader killed',color='#c0392b',fontsize=8); a1.text(31.4,650,'orderer restarted',color='#555',fontsize=8)
a1.axhline(100,color='#bbb',lw=0.8); a1.text(-19.5,125,'offered load 100 TPS',fontsize=7.5,color='#777')
a1.set_ylabel('Committed TPS (2 s bins)'); a1.set_ylim(0,720); a1.legend(frameon=False,loc='upper left',bbox_to_anchor=(0,0.93))
a2.set_yscale('log'); a2.set_ylabel('Median latency (s)'); a2.set_xlabel('Time since the leader orderer was killed (s), by commit time (top) and submit time (bottom)')
a2.set_yticks([0.1,1,10,40]); a2.set_yticklabels(['0.1','1','10','40'])
fig.tight_layout(); fig.savefig('/home/claude/figs/Fig_leader_crash.png',dpi=300)
