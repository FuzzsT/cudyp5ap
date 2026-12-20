using System;
using System.IO;
using System.Drawing;
using System.Diagnostics;
using System.Windows.Forms;
using System.Threading.Tasks;

class Creator : Form {
    static readonly string root=AppDomain.CurrentDomain.BaseDirectory;
    TextBox status=new TextBox();
    string folder;
    bool busy;
    Button open;
    static string Stock(string input) {
        byte[] image=input==null?StockRecovery.Download():StockRecovery.Local(input);
        return StockRecovery.Export(image,root);
    }
    static void CheckTool() {
        string tool=Path.Combine(root,"P5Check.exe");
        if(!File.Exists(tool)) throw new Exception("Rozpakuj caly ZIP.");
        Process.Start(new ProcessStartInfo(tool){WorkingDirectory=root,UseShellExecute=true});
    }
    Button Add(string text,int x,int y,int width,Action click) {
        var b=new Button{Text=text,Left=x,Top=y,Width=width,Height=42,FlatStyle=FlatStyle.Flat,BackColor=Color.FromArgb(21,83,104),ForeColor=Color.White};
        b.Click+=(s,e)=>{if(!busy)try{click();}catch(Exception ex){status.Text=ex.Message;}};
        Controls.Add(b);return b;
    }
    void Caption(string text,int y,bool title) {
        Controls.Add(new Label{Text=text,Left=24,Top=y,Width=612,Height=48,Font=title?new Font("Segoe UI",13,FontStyle.Bold):Font});
    }
    async void Make(string path) {
        if(busy)return;
        busy=true;open.Enabled=false;
        status.Text="Sprawdzam rozmiar i SHA-256...";
        try {
            string file=await Task.Run(()=>Stock(path));
            folder=Path.GetDirectoryName(file);
            status.Text="Gotowe. Tftpd64 > Current Directory:\r\n"+folder+"\r\nrecovery.bin | SHA256 "+StockRecovery.BinHash;
            open.Enabled=true;
        }catch(Exception e){status.Text="STOP. "+e.Message;}
        finally{busy=false;}
    }
    public Creator(string input) {
        Text="Cudy P5   /   Auto Creator 1.0 RC1";
        Font=new Font("Segoe UI",10);AutoScaleMode=AutoScaleMode.Dpi;
        ClientSize=new Size(660,532);BackColor=Color.White;StartPosition=FormStartPosition.CenterScreen;
        FormBorderStyle=FormBorderStyle.FixedDialog;MaximizeBox=false;
        Caption("1   Przywracanie fabryczne Cudy R21",20,true);
        Caption("Wybierz lub upusc oryginalny ZIP / BIN 2.4.27. Powstanie oddzielny folder TFTP. Przywracanie OEM moze usunac OpenWrt. Nie odblokowuje instalacji.",62,false);
        Add("Wybierz ZIP lub BIN",24,119,200,()=>{using(var d=new OpenFileDialog{Filter="Cudy R21|*.zip;*.bin"})if(d.ShowDialog()==DialogResult.OK)Make(d.FileName);});
        Add("Pobierz z Cudy",234,119,180,()=>Make(null));
        open=Add("Otworz folder TFTP",424,119,210,()=>Process.Start("explorer.exe","\""+folder+"\""));open.Enabled=false;
        status.SetBounds(24,178,610,122);status.Multiline=true;status.ReadOnly=true;status.ScrollBars=ScrollBars.Vertical;
        status.Text="Program tworzy pliki lokalnie. Nie uruchamia serwera ani zapisu do NAND.";Controls.Add(status);
        Caption("2   OpenWrt na oryginalnym ukladzie dual",325,true);
        Caption("Tylko dla dzialajacego OpenWrt cudy,p5. Wpisz IP w konsoli, potem TEST. ENTER zamiast IP pobiera tylko sysupgrade.bin. Nie wgrywaj go przez TFTP.",367,false);
        Add("Otworz P5Check / SSH",24,425,280,CheckTool);
        Add("Instrukcja",318,425,180,()=>Process.Start("notepad.exe","\""+Path.Combine(root,"README-PL.txt")+"\""));
        Caption("Bez UART • Bez automatycznej instalacji • Windows x64",487,false);
        AllowDrop=true;
        DragEnter+=(s,e)=>{if(!busy && e.Data.GetDataPresent(DataFormats.FileDrop))e.Effect=DragDropEffects.Copy;};
        DragDrop+=(s,e)=>{string[] a=e.Data.GetData(DataFormats.FileDrop) as string[];if(a!=null && a.Length==1)Make(a[0]);};
        Shown+=(s,e)=>{if(input!=null)Make(input);};
        FormClosing+=(s,e)=>{if(busy)e.Cancel=true;};
    }
    [STAThread] static int Main(string[] args) {
        if(args.Length==2 && args[0]=="--export"){
            try{Stock(args[1]=="--download"?null:args[1]);return 0;}catch(Exception){return 1;}
        }
        Application.EnableVisualStyles();
        Application.Run(new Creator(args.Length==1?args[0]:null));return 0;
    }
}
