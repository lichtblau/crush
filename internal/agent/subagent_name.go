package agent

import (
	"math/rand/v2"
	"strings"
	"sync"
)

// subagentFirstName pairs the ASCII key a model types with the accented
// form a person reads.
type subagentFirstName struct {
	key     string
	display string
}

// subagentFirstNames starts with names borrowed from charmbracelet/creeper.
var subagentFirstNames = []subagentFirstName{
	{"ada", "Ada"},
	{"ai", "Ai"},
	{"akiko", "Akiko"},
	{"alejandra", "Alejandra"},
	{"amelie", "Amélie"},
	{"amina", "Amina"},
	{"amy", "Amy"},
	{"an", "An"},
	{"anjali", "Anjali"},
	{"aoi", "Aoi"},
	{"arya", "Arya"},
	{"astrid", "Astrid"},
	{"asuka", "Asuka"},
	{"athena", "Athena"},
	{"aurora", "Aurora"},
	{"ayame", "Ayame"},
	{"beatrix", "Beatrix"},
	{"betty", "Betty"},
	{"bianca", "Bianca"},
	{"buffy", "Buffy"},
	{"candice", "Candice"},
	{"candy", "Candy"},
	{"celeste", "Céleste"},
	{"chiara", "Chiara"},
	{"chuck", "Chuck"},
	{"cindy", "Cindy"},
	{"clara", "Clara"},
	{"cleo", "Cleo"},
	{"connie", "Connie"},
	{"constance", "Constance"},
	{"daiyu", "Daiyu"},
	{"dana", "Dana"},
	{"daphne", "Daphne"},
	{"dorothy", "Dorothy"},
	{"eloise", "Eloise"},
	{"emily", "Emily"},
	{"eowyn", "Éowyn"},
	{"esme", "Esmé"},
	{"fiona", "Fiona"},
	{"freya", "Freya"},
	{"frida", "Frida"},
	{"grace", "Grace"},
	{"hana", "Hana"},
	{"harper", "Harper"},
	{"hedy", "Hedy"},
	{"hermione", "Hermione"},
	{"hikari", "Hikari"},
	{"hinata", "Hinata"},
	{"hua", "Hua"},
	{"ingrid", "Ingrid"},
	{"isla", "Isla"},
	{"jia", "Jia"},
	{"jing", "Jing"},
	{"juno", "Juno"},
	{"kaori", "Kaori"},
	{"karen", "Karen"},
	{"katniss", "Katniss"},
	{"kavya", "Kavya"},
	{"kieran", "Kieran"},
	{"kiko", "Kiko"},
	{"koharu", "Koharu"},
	{"lan", "Lan"},
	{"leia", "Leia"},
	{"leilani", "Leilani"},
	{"lihua", "Lihua"},
	{"linda", "Linda"},
	{"ling", "Ling"},
	{"lisbeth", "Lisbeth"},
	{"luke", "Luke"},
	{"luna", "Luna"},
	{"madeline", "Madeline"},
	{"maeve", "Maeve"},
	{"matilda", "Matilda"},
	{"maya", "Maya"},
	{"mei", "Mei"},
	{"meilin", "Meilin"},
	{"miku", "Miku"},
	{"mindy", "Mindy"},
	{"miyu", "Miyu"},
	{"moana", "Moana"},
	{"momo", "Momo"},
	{"motoko", "Motoko"},
	{"mulan", "Mulan"},
	{"nancy", "Nancy"},
	{"natsuki", "Natsuki"},
	{"neo", "Neo"},
	{"ning", "Ning"},
	{"noemie", "Noémie"},
	{"octavia", "Octavia"},
	{"ophelia", "Ophelia"},
	{"padme", "Padmé"},
	{"pepper", "Pepper"},
	{"phoebe", "Phoebe"},
	{"pippi", "Pippi"},
	{"priya", "Priya"},
	{"qiao", "Qiao"},
	{"qing", "Qing"},
	{"ramona", "Ramona"},
	{"rei", "Rei"},
	{"rin", "Rin"},
	{"ripley", "Ripley"},
	{"ruby", "Ruby"},
	{"sakura", "Sakura"},
	{"sarah", "Sarah"},
	{"sasha", "Sasha"},
	{"saskia", "Saskia"},
	{"scarlett", "Scarlett"},
	{"shuri", "Shuri"},
	{"simone", "Simone"},
	{"sofia", "Sofía"},
	{"sora", "Sora"},
	{"sumire", "Sumire"},
	{"tomoe", "Tomoe"},
	{"trinity", "Trinity"},
	{"valentina", "Valentina"},
	{"vesper", "Vesper"},
	{"violet", "Violet"},
	{"willow", "Willow"},
	{"winona", "Winona"},
	{"xia", "Xia"},
	{"xiu", "Xiu"},
	{"xochitl", "Xóchitl"},
	{"yoko", "Yoko"},
	{"yue", "Yue"},
	{"yui", "Yui"},
	{"yun", "Yun"},
	{"yuna", "Yuna"},
	{"zelda", "Zelda"},
}

// subagentNamer cycles through one shuffle of the first names, so a name
// never repeats until every other one has been used.
type subagentNamer struct {
	once  sync.Once
	mu    sync.Mutex
	order []int
	next  int
}

// name puts the next first name in front of label: "date-impl" becomes
// something like "betty-date-impl".
func (n *subagentNamer) name(label string) string {
	label = strings.TrimSpace(label)
	if label == "" {
		return ""
	}
	n.once.Do(func() { n.order = rand.Perm(len(subagentFirstNames)) })
	n.mu.Lock()
	first := subagentFirstNames[n.order[n.next%len(n.order)]]
	n.next++
	n.mu.Unlock()
	return first.key + "-" + label
}

func splitSubagentName(name string) (subagentFirstName, string, bool) {
	for _, first := range subagentFirstNames {
		if rest, ok := strings.CutPrefix(name, first.key+"-"); ok && rest != "" {
			return first, rest, true
		}
	}
	return subagentFirstName{}, name, false
}

// SubagentDisplayName splits a subagent's name into its accented first name
// and its label. A label without a first name comes back with first empty.
func SubagentDisplayName(name string) (first, label string) {
	f, label, _ := splitSubagentName(name)
	return f.display, label
}
