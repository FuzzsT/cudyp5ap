"""Windows CI only. Local SSH fixture, ephemeral port and keys. No command execution."""
import hashlib, pathlib, shlex, socket, subprocess, threading, time
import paramiko
P = pathlib.Path
ssh = P.home()/'.ssh'
ssh.mkdir(exist_ok=True)
cfg = ssh/'config'
key = ssh/'p5-ci-key'
known = ssh/'p5-ci-known'
assert not any(f.exists() for f in (cfg,key,known))
subprocess.run(['ssh-keygen','-q','-t','ed25519','-f',str(key),'-N',''],check=True)
pub = P(str(key)+'.pub').read_text().split()[1]
host = paramiko.RSAKey.generate(2048)
sock=socket.socket()
sock.bind(('127.0.0.1',0))
sock.listen()
sock.settimeout(30)
port=sock.getsockname()[1]
known.write_text(f'[127.0.0.1]:{port} {host.get_name()} {host.get_base64()}\n')
addr='192.168.253.234'
expected='exec 2>&1\n'+P('../syscheck/check.sh').read_text()
class Server(paramiko.ServerInterface):
    def __init__(self):
        self.ready=threading.Event()
    def get_allowed_auths(self,user): return 'publickey'
    def check_auth_publickey(self,user,k):
        return paramiko.AUTH_SUCCESSFUL if user=='root' and k.get_base64()==pub else paramiko.AUTH_FAILED
    def check_channel_request(self,k,i):
        return paramiko.OPEN_SUCCEEDED if k=='session' else paramiko.OPEN_FAILED_ADMINISTRATIVELY_PROHIBITED
    def check_channel_exec_request(self,ch,cmd):
        self.cmd=cmd.decode()
        self.ready.set()
        return True
def run(reject,offline=False):
    proc=subprocess.Popen(['.\\P5Check.exe'],stdin=subprocess.PIPE)
    try:
        proc.stdin.write((addr+(':'+str(port)+'\n\n' if offline else '\nTEST\n')).encode())
        proc.stdin.close()
        for mode in (('check',) if offline else ('check','test')):
            conn,peer=sock.accept()
            assert peer[0]=='127.0.0.1'
            t=paramiko.Transport(conn)
            t.add_server_key(host)
            s=Server()
            t.start_server(server=s)
            c=t.accept(15)
            assert c and s.ready.wait(10)
            assert shlex.split(s.cmd)==['sh','-c',expected,'p5',mode],repr(s.cmd[:260])
            c.settimeout(20)
            data=bytearray()
            while True:
                block=c.recv(65536)
                if not block: break
                data.extend(block)
            if mode=='check':
                assert not data
                c.sendall(b'P5_DUAL_OK\n')
            else:
                assert len(data)==16343297
                assert hashlib.sha256(data).hexdigest()=='8f1d9861ff93befe9c33d90d02af3abcdceef06478f173df519aad223d50c022'
                c.sendall(b'Invalid image (fixture)\n' if reject else b'P5_IMAGE_TEST_OK\n')
            c.send_exit_status(int(reject and mode=='test'))
            c.shutdown_write()
            time.sleep(.15)
            c.close()
            t.close()
        assert proc.wait(timeout=10)==int(reject)
        report=max(P('.').glob('P5-report*.txt'),key=lambda p:p.stat().st_mtime_ns).read_text()
        if offline:
            assert 'P5_DUAL_OK' in report and not list(P('.').glob('*.bin'))
            print('PASS: offline custom port, no BIN')
            return
        assert ('Invalid image (fixture)' if reject else 'P5_IMAGE_TEST_OK') in report
        print('PASS: Windows OpenSSH, full BIN, report, reject=',reject)
    finally:
        if proc.poll() is None: proc.kill()
try:
    cfg.write_text(f'Host {addr}\n HostName 127.0.0.1\n Port {port}\n IdentityFile ~/.ssh/p5-ci-key\n IdentitiesOnly yes\n UserKnownHostsFile ~/.ssh/p5-ci-known\n BatchMode yes\n')
    image=next(P('.').glob('*.bin'))
    image.rename('saved.tmp')
    try: run(False,True)
    finally: P('saved.tmp').rename(image)
    run(False)
    run(True)
finally:
    sock.close()
    for f in (cfg,key,P(str(key)+'.pub'),known): f.unlink(missing_ok=True)
