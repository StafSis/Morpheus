import setuptools

with open("README.md", "r") as fh:
    long_description = fh.read()


class BinaryDistribution(setuptools.Distribution):
    def has_ext_modules(_):
        return True


setuptools.setup(
    name="morpheus",
    version="1.0.4",
    author="STAF SISTEMAS",
    author_email="diogo.menezes@stafsistemas.com.br",
    description="Pequena biblioteca para facilitar a integração com a API da Betha sistemas gerando tokens de acesso válidos",
    long_description=long_description,
    long_description_content_type="text/markdown",
    url="https://github.com/StafSis/Morpheus",
    packages=setuptools.find_packages(),
    classifiers=[
        "Programming Language :: Python :: 3",
        "License :: OSI Approved :: BSD License",
        "Operating System :: OS Independent",
    ],
    include_package_data=True,
    distclass=BinaryDistribution,
)
