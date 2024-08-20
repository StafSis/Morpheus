# Como compilar para lib python?

```
gopy build -output=out staf.com.br/morpheus
gopy pkg -output=out -package-prefix="morph" staf.com.br/morpheus
```

# Como utilizar a versão já compilada?
```bash
cd out
python
```
Dentro do python:
```python
from morpheus import morpheus
morpheus.GetNewToken("token","url")
```

# Como instalar a lib com o pip?
Instale os modulos necessários:
```bash
pip install wheel
pip install setuptools
```

Gerar .whl distribuível, a partir do script `setup.py`
```bash
cd out
python ./setup.py bdist_wheel
pip install /path/to/wheelfile.whl
```

Depois de instalar, a utilização pode ser feita em qualquer projeto por meio de:
```python
from morpheus import morpheus
morpheus.GetNewToken("token","url")
```s
