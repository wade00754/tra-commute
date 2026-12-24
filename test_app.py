import unittest
from app import A,B,H,K,C,T,parse,search,sample

class Test(unittest.TestCase):
    def test_both(self):
        for a,b in [(A,B),(B,A)]:
            p=search(sample(a,b,480),a,b,480,5)
            self.assertEqual([r[-1]['e'] for r in p],[532,545,548,566,603])
            self.assertEqual(p[2][0]['y'],K)
            self.assertEqual([r['y'] for r in p[0]], [H,C,B] if a==A else [T,H,A])
    def test_gap(self):
        for gap,e in [(6,52),(7,68),(8,86)]:
            self.assertEqual(search(sample(A,B,0),A,B,0,gap)[0][-1]['e'],e)
    def test_midnight(self):
        row=dict(TrainInfo=dict(TrainNo='1',TrainTypeName=dict(Zh_tw='區間')),
                 StopTimes=[dict(StopSequence=i,StationName=dict(Zh_tw=n),DepartureTime=t)
                            for i,(n,t) in enumerate([(A,'23:48'),(B,'00:40')])])
        self.assertEqual(parse(dict(TrainTimetables=[row]))[0][2][B][0],1480)
    def test_overtake(self):
        trains=sample(A,B,0)+[('x','區間快',{A:(40,40),B:(50,50)})]
        self.assertEqual(search(trains,A,B,0,5)[0][0]['no'],'x')
