using System;
using System.IO;
using System.Collections.Generic;
using System.Reflection;
using System.Reflection.Emit;
using System.Reflection.Metadata;
using System.Reflection.Metadata.Ecma335;
using System.Reflection.PortableExecutable;
public class ApiCallEvidence {
    public string Type { get; set; }
    public string Method { get; set; }
    public string[] Strings { get; set; }
    public string[] Calls { get; set; }
}
public static class ModuleApiReader {
    static Dictionary<ushort,OpCode> Codes() {
        var codes=new Dictionary<ushort,OpCode>();
        foreach(var f in typeof(OpCodes).GetFields(BindingFlags.Public|BindingFlags.Static))
            if(f.FieldType==typeof(OpCode)) { var op=(OpCode)f.GetValue(null); codes[(ushort)op.Value]=op; }
        return codes;
    }
    public static List<ApiCallEvidence> Read(byte[] dll) {
        var results = new List<ApiCallEvidence>();
        var codes=Codes();
        using (var stream = new MemoryStream(dll))
        using (var pe = new PEReader(stream)) {
            if (!pe.HasMetadata) return results;
            var md = pe.GetMetadataReader();
            foreach (var th in md.TypeDefinitions) {
                var t = md.GetTypeDefinition(th);
                var typeName = md.GetString(t.Name);
                var parent = t.GetDeclaringType();
                while(!parent.IsNil) { var pt=md.GetTypeDefinition(parent); typeName=md.GetString(pt.Name)+"+"+typeName; parent=pt.GetDeclaringType(); }
                foreach (var mh in t.GetMethods()) {
                    var method = md.GetMethodDefinition(mh);
                    if (method.RelativeVirtualAddress == 0) continue;
                    byte[] il;
                    try { il = pe.GetMethodBody(method.RelativeVirtualAddress).GetILBytes(); } catch { continue; }
                    var strings = new List<string>();
                    var calls = new List<string>();
                    for (int i=0; i<il.Length;) {
                        ushort value=il[i++];
                        if(value==0xfe) { if(i==il.Length) break; value=(ushort)(0xfe00|il[i++]); }
                        OpCode op;
                        if(!codes.TryGetValue(value,out op)) throw new BadImageFormatException("Unknown IL opcode");
                        int size=0;
                        switch(op.OperandType) {
                            case OperandType.InlineNone: break;
                            case OperandType.ShortInlineBrTarget: case OperandType.ShortInlineI: case OperandType.ShortInlineVar: size=1; break;
                            case OperandType.InlineVar: size=2; break;
                            case OperandType.InlineI8: case OperandType.InlineR: size=8; break;
                            case OperandType.InlineSwitch: size=4+4*BitConverter.ToInt32(il,i); break;
                            default: size=4; break;
                        }
                        if(size < 0 || i+size>il.Length) throw new BadImageFormatException("Invalid IL operand");
                        if(op.OperandType==OperandType.InlineString) {
                            int token=BitConverter.ToInt32(il,i);
                            strings.Add(md.GetUserString(MetadataTokens.UserStringHandle(token & 0xffffff)));
                        }
                        if(op.OperandType==OperandType.InlineMethod || op.OperandType==OperandType.InlineField) {
                            int token=BitConverter.ToInt32(il,i), table=(int)((uint)token>>24);
                            string name=null;
                            if(table==6) name=md.GetString(md.GetMethodDefinition(MetadataTokens.MethodDefinitionHandle(token & 0xffffff)).Name);
                            if(table==10) name=md.GetString(md.GetMemberReference(MetadataTokens.MemberReferenceHandle(token & 0xffffff)).Name);
                            if(table==4) name="FIELD:"+md.GetString(md.GetFieldDefinition(MetadataTokens.FieldDefinitionHandle(token & 0xffffff)).Name);
                            if(name!=null) calls.Add(name);
                        }
                        i+=size;
                    }
                    if(strings.Exists(s=>s.StartsWith("/Teams.")||s.StartsWith("/Skype.")||s.Contains("graph.microsoft.com")) || calls.Exists(s=>s=="FIELD:Get"||s=="FIELD:Post"||s=="FIELD:Patch"||s=="FIELD:Put"||s=="FIELD:Delete"))
                        results.Add(new ApiCallEvidence { Type = typeName, Method = md.GetString(method.Name), Strings = strings.ToArray(), Calls = calls.ToArray() });
                }
            }
        }
        return results;
    }
}
