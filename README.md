# go-image-optimizer

- GPT로 만들어서 수정한 프로그램입니다.
- 각종 프로그램 백엔드에 이식하기 위해 제작하였습니다.
- 개별 바이너리로 다운로드 받아서 사용 가능합니다.

## 책임의 부인

- 이 프로그램을 사용하거나 가공하는 것은 자유입니다.
- 제작자 및 서명자는 이 프로그램을 사용함으로 인해서 발생하는 피해는 변상하지 않으며 책임지지 않습니다.
- 이 프로그램의 예문을 사용하여 발생하는 피해는 모두 사용자 본인이 책임져야합니다.

## 기본제공인수

- out, `webp`, 출력 포맷: webp | jpg | png
- q, `85`, 품질 (JPG/WEBP: 0-100, PNG에는 적용되지 않음)
- lossless, `false`, WebP 무손실 인코딩
- method, `4`, WebP 인코딩 방법(0~6)
- png-level, `default`, PNG 압축: fastest|default|best
- bg, `#ffffff`, JPG 변환 시 투명 배경색(hex RGB)
- outdir, `out`, 출력 디렉터리
- jobs, `0`, 동시 처리 개수(0=CPU 코어 수)
- overwrite, `true`, "기존 파일 덮어쓰기

## 사용방법

- 사용방법은 아래 커맨드를 참고하세요

### OS X / Linux

```sh
sh run.sh -outdir ./ -q 80 input.jpg output.webp
```

### Windows

```powershell
.\image-optimizer-windows-amd64.exe -outdir . -q 80 icon.png output.webp
```

### PHP에서 사용할 때

- 아래 코드는 예시로 작성하였습니다.
- 반드시 안전한 이름으로 수정해서 이용해주세요.
- PHP에서 GD를 사용하는 것 보다는 매우 간편한 방법이기는 하지만, 보안상의 위험이 따를 수 있습니다.

```php
<?php
$imageName = 'flower.png';
$outputName = 'flower-optimize.webp';

$cmd = shell_exec("sh run.sh -outdir . -q 80 '{$imageName}' '{$outputName}'");

$result = json_decode($cmd, true);

if ( $result['status'] ) {
    // 성공시 작업
} else {
    // 실패시 작업
}
```
