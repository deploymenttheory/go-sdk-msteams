These responses are synthetic offline recovery inputs, not captured successful
tenant mutations. They retain a case-sensitive URI setting and an unknown field
while exercising sparse restoration of both Boolean values. The URI is data;
tests never fetch it or send it in a restoration PATCH.
