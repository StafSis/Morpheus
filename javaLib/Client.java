import com.sun.jna.*;
import java.util.*;

public class Client {
    public interface Morpheus extends Library{
        public class GoString extends Structure {
            public static class ByValue extends GoString implements Structure.ByValue {}
            public String p;
            public long n;
            protected List getFieldOrder(){
                return Arrays.asList(new String[]{"p","n"});
            }

        }
        //func GetToken(token string, url string) (string, string)
        String GetToken(GoString.ByValue token, GoString.ByValue url);
    }

    public static String GetToken(String token_, String url_){
        Morpheus morpheus = (Morpheus) Native.loadLibrary("./morpheus.so", Morpheus.class);
        Morpheus.GoString.ByValue token = new Morpheus.GoString.ByValue();
        token.p = token_;
        token.n = token.p.length();
        Morpheus.GoString.ByValue url = new Morpheus.GoString.ByValue();
        url.p = url_;
        url.n = url.p.length();

        return(morpheus.GetToken(token, url));
    }

    public static void main(String[] args){}
}