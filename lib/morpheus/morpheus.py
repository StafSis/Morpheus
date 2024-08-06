import ctypes
import time

def getNewToken(token : str, url : str) -> str:
    morpheusLib = ctypes.CDLL('./morpheus.so')
    getToken = morpheusLib.GetNewToken
    getToken.argtypes = [ctypes.c_char_p, ctypes.c_char_p]
    getToken.restype = ctypes.c_char_p
    rawResultPointer = getToken(token.encode("utf-8"), url.encode("utf-8"))
    rawResult = ctypes.string_at(rawResultPointer)
    token = rawResult.decode('utf-8')
    return token

