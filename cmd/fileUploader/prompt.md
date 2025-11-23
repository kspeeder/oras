我们要依赖 oras 的库，实现把一个文件上传到 Github 到 ghcr.io  。

文件有大的，小的。大的会超过 5G，小的可能不到 20M。
如果超大的文件，我们应该拆分为一个 layer 200M，保证一个 layer 不至于很大。
也可能上传几个文件到一个仓库，也有大的，小的。但是上传多个文件的时候，文件不会很多。

我们需要实现一个独立的 OCI Image 格式，兼容上面几种文件上传的情况，而且还要保证 docker pull 的时候，要提示友好的失败。因为我们的文件实际上不兼容标准 docker 格式。

希望实现本项目代码，达到上传一个大文件，或者多少文件到 ghcr.io 仓库，变成 package 的目的。

我们应该充分利用好下面文档提示的一些信息，利用下面的信息我们可以设计更好的 OCI Image 格式：

Manifest Config
According to OCI Image Manifest Specification, the property config is required by an image manifest. Since oras does not make use of the configuration object, an empty JSON object {} is used by default when pushing, and never being fetched when pulling.

The descriptor of the default configuration object is fixed as follows.

{
    "mediaType": "application/vnd.oci.image.config.v1+json",
    "digest": "sha256:44136fa355b3678a1146ad16f7e8649e94fb4fc21fe77e8310c060f61caaff8a",
    "size": 2
}


Customize config
To push a file hi.txt with the custom manifest config file config.json, you can run:

oras push --config config.json localhost:5000/hello:latest hi.txt

The media type of the config is set to the default value application/vnd.unknown.config.v1+json.

Similar to the file reference, it is possible to change the media type of the manifest config. To push a file hi.txt with the custom manifest config file config.json with the custom media type application/vnd.oras.config.v1+json, run

oras push --config config.json:application/vnd.oras.config.v1+json localhost:5000/hello:latest hi.txt


In addition, it is possible to pass a null device /dev/null (NUL on Windows) to oras for an empty config file.

oras push --config /dev/null:application/vnd.oras.config.v1+json localhost:5000/hello:latest hi.txt


Docker behaviors
The config used by oras is not a real config. Therefore, the pushed image cannot be recognized or pulled by docker as expected. In this section, docker behaviors are shown given various configurations.

Empty config file
$ oras push --export-manifest /dev/null localhost:5000/hello:latest hi.txt
Uploading a948904f2f0f hi.txt
Pushed localhost:5000/hello:latest
Digest: sha256:34897815cbf060e1d11b4c2938c7476d9326269e2179aef3559ce25af11a9ced
$ docker pull localhost:5000/hello:latest
latest: Pulling from hello
a948904f2f0f: Extracting [==================================================>]      12B/12B
unexpected end of JSON input


Empty JSON object
$ cat config.json
{}
$ oras push --config config.json localhost:5000/hello:latest hi.txt
Uploading a948904f2f0f hi.txt
Pushed localhost:5000/hello:latest
Digest: sha256:44d13da4d42a20ceed7ee3411b103a6f82ef02a2eac981d5e3d799c41e3015d7
$ docker pull localhost:5000/hello:latest
latest: Pulling from hello
a948904f2f0f: Pulling fs layer
invalid rootfs in image configuration

Arbitrary OS
$ cat config.json
{
    "architecture": "cloud",
    "os": "oras"
}
$ oras push --config config.json localhost:5000/hello:latest hi.txt
Uploading a948904f2f0f hi.txt
Pushed localhost:5000/hello:latest
Digest: sha256:e6428c9cb88505a1859a01f4b7602bdb263d5f65399ef72d3397afd9bfb25b2c
$ docker pull localhost:5000/hello:latest
latest: Pulling from hello
a948904f2f0f: Extracting [==================================================>]      12B/12B
operating system is not supported


Arbitrary config media type
$ oras push --artifact-type application/vnd.oras.config.v1+json localhost:5000/hello:latest hi.txt
Uploading a948904f2f0f hi.txt
Pushed localhost:5000/hello:latest
Digest: sha256:5d8ea018049870aab566350660b9a003c646a7f955f9996d35cc0c71bf41b3d0
$ docker pull localhost:5000/hello:latest
Error response from daemon: Encountered remote "application/vnd.oras.config.v1+json"(unknown) when fetching


Layers are not pulled in this case. Thus it is encouraged to specify customized config media type.

Additionally, the latest version of dockerd recognizes OCI manifests and does not verify the OCI config media type.

By Adding a Key-Value Pair
Pushing with Annotation
oras push --annotation "key=val" localhost:5000/hello:v1 artifact.txt

Expected Output:

Uploading a948904f2f0f artifact.txt
Uploaded  a948904f2f0f artifact.txt
Pushed [registry] localhost:5000/hello:v1
Digest: sha256:6a1df0710d2fbd3179202ff70f40c28bfa9c7ec3b9d6fc282609a904d13b86e9

Attaching with Annotations
oras attach --artifact-type doc/example --annotation "key1=val1" --annotation "key2=val2" localhost:5000/hello:v1 attach.txt


Expected Output:

Uploading 56f86ed6584a attach.txt
Uploaded  56f86ed6584a attach.txt
Attached to [registry] localhost:5000/hello@sha256:00d4dc3c98f5060b2fd751bc77e415e995ece8d6d2e8d630bbd6de371f44fc3a
Digest: sha256:fae55c9d8640525a49d7ac18a36390e2cdc2742c68d68487882703f22df69ae7


Using a JSON File
Make Annotations File
Users can make annotations to the manifest, the config, and individual files (i.e. layers) by the --annotation-file file option if they would like to do so using a .json file.

The annotations file is a JSON file with the following format:

{
  "<filename>": {
    "<annotation_key>": "annotation_value"
  }
}

There are two special filenames / entries:

$config is reserved for the annotation of the manifest config.
$manifest is reserved for the annotation of the manifest itself.
For instance, the following annotation file annotations.json:

{
  "$config": {
    "hello": "world"
  },
  "$manifest": {
    "foo": "bar"
  },
  "cake.txt": {
    "fun": "more cream"
  }
}

Pushing the File With Annotations
In order to add annotations using the annotations.json, you may run the following command:

oras push --annotation-file annotations.json localhost:5000/club:party cake.txt juice.txt


The push command would upload the blob and put a manifest. Running the following command to output the manifest:

oras manifest fetch localhost:5000/club:party --pretty

Expected Output:

{
  "schemaVersion": 2,
  "config": {
    "mediaType": "application/vnd.oci.image.config.v1+json",
    "digest": "sha256:44136fa355b3678a1146ad16f7e8649e94fb4fc21fe77e8310c060f61caaff8a",
    "size": 2,
    "annotations": {
      "hello": "world"
    }
  },
  "layers": [
    {
      "mediaType": "application/vnd.oci.image.layer.v1.tar",
      "digest": "sha256:22af0898315a239117308d39acd80636326c4987510b0ec6848e58eb584ba82e",
      "size": 6,
      "annotations": {
        "fun": "more cream",
        "org.opencontainers.image.title": "cake.txt"
      }
    },
    {
      "mediaType": "application/vnd.oci.image.layer.v1.tar",
      "digest": "sha256:be6fe11876282442bead98e8b24aca07f8972a763cd366c56b4b5f7bcdd23eac",
      "size": 7,
      "annotations": {
        "org.opencontainers.image.title": "juice.txt"
      }
    }
  ],
  "annotations": {
    "foo": "bar"
  }
}