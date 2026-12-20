from pathlib import Path
import subprocess
cases=[
    ('Board: R21','OEM'),
    ('Board: cudy,p5-ubootmod','LAYOUT'),
    ('Connection refused','SSH-PORT'),
    ('Host key verification failed','SSH-KEY'),
    ('Permission denied (publickey,password).','SSH-AUTH'),
    ('Invalid signatures','SIGNATURE'),
    ('Image metadata not found','METADATA'),
    ('Invalid image','IMAGE'),
    ('No space left on device','SPACE'),
    ('STOP: SHA256','HASH'),
    ('No sysupgrade -T','TEST'),
    ('P5_IMAGE_TEST_OK','UNKNOWN'),
    ('Board: cudy,p5\nP5_DUAL_OK','UNKNOWN'),
]
for index,(message,key) in enumerate(cases):
    p=Path('Test (1).'+('TXT' if index%2 else 'log'))
    p.write_text('secret-mark-999\n'+message,encoding='utf-16' if index%2 else 'utf-8-sig')
    orig=p.read_bytes()
    result=subprocess.run(['.\\P5Check.exe',str(p)],input=b'',capture_output=True,timeout=10)
    assert result.returncode==0 and ('['+key+']').encode() in result.stdout, result
    assert b'secret-mark-999' not in result.stdout+result.stderr
    if key!='UNKNOWN': assert b'wiersz 2' in result.stdout
    assert orig==p.read_bytes() and not list(Path('.').glob('*.bin'))
    p.unlink()
print('PASS: offline TXT and LOG',len(cases))
