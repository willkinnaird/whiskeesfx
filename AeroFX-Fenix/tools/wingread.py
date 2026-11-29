import json,sys
import numpy as np
def load(gl, bn):
    g=json.load(open(gl)); b=open(bn,"rb").read()
    def acc(i):
        a=g["accessors"][i]; bv=g["bufferViews"][a["bufferView"]]
        n={"SCALAR":1,"VEC2":2,"VEC3":3,"VEC4":4,"MAT4":16}[a["type"]]
        dt={5126:np.float32,5123:np.uint16,5121:np.uint8,5125:np.uint32}[a["componentType"]]
        off=bv.get("byteOffset",0)+a.get("byteOffset",0); stride=bv.get("byteStride",0); item=np.dtype(dt).itemsize*n
        if stride and stride!=item:
            raw=np.frombuffer(b,dtype=np.uint8,count=stride*(a["count"]-1)+item,offset=off)
            idx=np.arange(a["count"])[:,None]*stride+np.arange(item)[None,:]
            return raw[idx].copy().view(dt).reshape(a["count"],n)
        return np.frombuffer(b,dtype=dt,count=a["count"]*n,offset=off).reshape(a["count"],n)
    return g,acc
def tris(g,acc,names):
    out=[]
    for m in g["meshes"]:
        if m.get("name") not in names: continue
        for p in m["primitives"]:
            P=acc(p["attributes"]["POSITION"]).astype(float); I=acc(p["indices"]).ravel().astype(int)
            out.append(P[I].reshape(-1,3,3))
    return np.concatenate(out)
