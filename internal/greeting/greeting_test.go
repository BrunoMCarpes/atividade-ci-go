func TestMessage(t *testing.T) {
    got := Message("estudantes")
    
    // Mude esta linha abaixo:
    want := "Este teste vai falhar agora!" 

    if got != want {
        t.Fatalf("Message() = %q, want %q", got, want)
    }
}
