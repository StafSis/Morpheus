# Building

## Como buildar biblioteca python?
```
pip install wheel
python setup.py bdist_wheel  
```

## Como instalar biblioteca?
```
pip install [morpheusBuildedFile].whl
```
Substituindo `[morpheusBuildedFile]` pelo nome do arquivo de dist (que provavelmente estará na pasta dist)


## Não deu certo?

Caso algum erro ocorra ao tentar executar o arquivo `setup.py`, deve-se criar um `venv`:
```
python3 -m venv venv
```

Posteriormente, ative o seu `venv`
### Linux:
```
source venv/bin/activate
```
### Windows:
```
venv/bin/Activate.ps1
```

E aí sim, repita o processo descrito do início.
