package panes

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/color/palette"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// No page is ever given a file of the user's. When one asks for files, it gets samples, which are made
// here for that and hold nothing of anyone's.

// Wants is what a page asks for when it wants files.
type Wants struct {
	Types   []SampleType `json:"types"`   // Those that it can be given. The first is the likeliest.
	Wrong   string       `json:"wrong"`   // The ending of a type that it says it doesn't take. Empty if it takes any.
	Several bool         `json:"several"` // Whether it takes more than one.
	Folder  bool         `json:"folder"`  // Whether it wants a whole folder.
	Drop    bool         `json:"drop"`    // Whether they are dropped on the page, and nothing is known of what it takes.
}

// SampleType is a type of file that there can be a sample of.
type SampleType struct {
	Ending string `json:"ending"` // Without the dot, as "png".
	Name   string `json:"name"`   // As "PNG picture".
	Real   bool   `json:"real"`   // Whether a program that reads such files can read it. Otherwise only the name is right.
}

// Sample is what someone chose to give a page.
type Sample struct {
	Kind   string `json:"kind"`   // "right", "several", "wrong", "empty", "large" or "awkward".
	Ending string `json:"ending"` // Its type.
	Size   int    `json:"size"`   // How large a large one is, in megabytes.
}

const (
	mostMegabytes = 500
	mostEndings   = 12
)

type madeOf struct {
	SampleType
	kinds []string // What pages call it. The first says what sort of thing it is, too.
	make  func() []byte
}

// known is every type that a sample can be made of.
var known = []madeOf{
	{SampleType{"png", "PNG picture", true}, []string{"image/png"}, func() []byte { return inMemory(func(w io.Writer) error { return png.Encode(w, drawn()) }) }},
	{SampleType{"jpg", "JPEG picture", true}, []string{"image/jpeg", "image/jpg", ".jpeg"}, func() []byte { return inMemory(func(w io.Writer) error { return jpeg.Encode(w, drawn(), nil) }) }},
	{SampleType{"gif", "GIF picture", true}, []string{"image/gif"}, func() []byte {
		flat := image.NewPaletted(drawn().Bounds(), palette.Plan9)
		draw.Draw(flat, flat.Bounds(), drawn(), image.Point{}, draw.Src)
		return inMemory(func(w io.Writer) error { return gif.Encode(w, flat, nil) })
	}},
	{SampleType{"webp", "WebP picture", true}, []string{"image/webp"}, func() []byte {
		tiny, _ := base64.StdEncoding.DecodeString("UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==")
		return tiny
	}},
	{SampleType{"svg", "SVG picture", true}, []string{"image/svg+xml"}, text(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 80 60"><rect width="80" height="60" fill="#f4ecdc"/><circle cx="40" cy="30" r="18" fill="#c4005f"/></svg>` + "\n")},
	{SampleType{"pdf", "PDF", true}, []string{"application/pdf"}, pdf},
	{SampleType{"txt", "Text", true}, []string{"text/plain"}, text("This is a sample.\nIt was made to try a form with.\n")},
	{SampleType{"csv", "CSV table", true}, []string{"text/csv", "application/csv"}, text("name,price,made\nRye,4.50,2026-01-05\nSourdough,5.25,2026-01-06\n\"Brioche, sweet\",3.75,2026-01-07\n")},
	{SampleType{"json", "JSON", true}, []string{"application/json", "text/json"}, text("{\"sample\": true, \"loaves\": [\"Rye\", \"Sourdough\"]}\n")},
	{SampleType{"xml", "XML", true}, []string{"application/xml", "text/xml"}, text("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<sample><loaf>Rye</loaf></sample>\n")},
	{SampleType{"md", "Markdown", true}, []string{"text/markdown"}, text("# A sample\n\nIt was made to try a form with.\n")},
	{SampleType{"docx", "Word document", true}, []string{"application/vnd.openxmlformats-officedocument.wordprocessingml.document"}, func() []byte {
		return zipped("[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`,
			"_rels/.rels", `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="r1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`,
			"word/document.xml", `<?xml version="1.0" encoding="UTF-8"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p><w:r><w:t>This is a sample.</w:t></w:r></w:p></w:body></w:document>`)
	}},
	{SampleType{"xlsx", "Excel sheet", true}, []string{"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"}, func() []byte {
		return zipped("[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`,
			"_rels/.rels", `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="r1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`,
			"xl/workbook.xml", `<?xml version="1.0" encoding="UTF-8"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Sample" sheetId="1" r:id="r1"/></sheets></workbook>`,
			"xl/_rels/workbook.xml.rels", `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="r1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`,
			"xl/worksheets/sheet1.xml", `<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="1"><c r="A1" t="inlineStr"><is><t>Rye</t></is></c><c r="B1"><v>4.5</v></c></row></sheetData></worksheet>`)
	}},
	{SampleType{"zip", "ZIP", true}, []string{"application/zip", "application/x-zip-compressed"}, func() []byte { return zipped("sample.txt", "This is a sample.\n") }},
	{SampleType{"wav", "WAV sound", true}, []string{"audio/wav", "audio/x-wav", "audio/wave"}, wav},
	// There is nothing here to make these with.
	{SampleType{"mp3", "MP3 sound", false}, []string{"audio/mpeg", "audio/mp3"}, nil},
	{SampleType{"mp4", "MP4 video", false}, []string{"video/mp4"}, nil},
	{SampleType{"webm", "WebM video", false}, []string{"video/webm"}, nil},
	{SampleType{"mov", "QuickTime video", false}, []string{"video/quicktime"}, nil},
	{SampleType{"avif", "AVIF picture", false}, []string{"image/avif"}, nil},
	{SampleType{"heic", "HEIC picture", false}, []string{"image/heic"}, nil},
	{SampleType{"doc", "Older Word document", false}, []string{"application/msword"}, nil},
	{SampleType{"xls", "Older Excel sheet", false}, []string{"application/vnd.ms-excel"}, nil},
}

// wantsFor returns what a field asks for that has this in its "accept", as in HTML: ".pdf", "image/*"
// or "image/png", with commas between.
func wantsFor(accept string) Wants {
	wants := Wants{Types: []SampleType{}}
	add := func(one SampleType) {
		if len(wants.Types) < mostEndings && !slices.ContainsFunc(wants.Types, func(other SampleType) bool { return other.Ending == one.Ending }) {
			wants.Types = append(wants.Types, one)
		}
	}
	taken := func(kind string) (found bool) {
		start, whole := strings.CutSuffix(kind, "/*")
		for _, one := range known {
			if "."+one.Ending == kind || slices.Contains(one.kinds, kind) || whole && strings.HasPrefix(one.kinds[0], start+"/") {
				add(one.SampleType)
				found = true
			}
		}
		return found
	}
	for kind := range strings.SplitSeq(accept, ",") {
		kind = strings.ToLower(strings.TrimSpace(kind))
		if kind == "" || taken(kind) {
			continue
		}
		// The page's words, so nothing goes in that isn't part of a name.
		if ending, dotted := strings.CutPrefix(kind, "."); dotted && ending != "" && len(ending) <= 12 && strings.Trim(ending, "abcdefghijklmnopqrstuvwxyz0123456789") == "" {
			add(SampleType{ending, strings.ToUpper(ending) + " file", false})
		}
	}
	if len(wants.Types) == 0 { // It takes any, or says nothing that is known.
		for _, one := range known {
			if one.make != nil {
				add(one.SampleType)
			}
		}
		return wants
	}
	for _, ending := range []string{"txt", "png", "pdf", "zip"} {
		if !wants.takes(ending) {
			wants.Wrong = ending
			break
		}
	}
	return wants
}

func (w Wants) takes(ending string) bool {
	return slices.ContainsFunc(w.Types, func(one SampleType) bool { return one.Ending == ending })
}

// samples are the files that were made for pages. A page may read one much later than it is given it,
// so they stay until the app quits.
type samples struct {
	folder string

	mu    sync.Mutex
	last  int
	ready map[string][]string // Where those are that were made already.
}

type sampleFile struct {
	name, ending string
	size         int64 // The least it has to be, or -1 for nothing in it at all.
}

// plan says which files are to be made of what was chosen, or why there are none.
func (w Wants) plan(chosen Sample) ([]sampleFile, error) {
	if chosen.Kind == "wrong" {
		if w.Wrong == "" {
			return nil, errors.New("the page takes any file, so there is no wrong one")
		}
		chosen.Ending = w.Wrong
	} else if !w.takes(chosen.Ending) {
		return nil, errors.New("there is no sample of that type")
	}
	one := sampleFile{"sample." + chosen.Ending, chosen.Ending, 0}
	switch chosen.Kind {
	case "right", "wrong":
	case "several":
		if !w.Several && !w.Drop && !w.Folder {
			return nil, errors.New("the page takes one file at a time")
		}
	case "empty":
		one.name, one.size = "empty."+chosen.Ending, -1
	case "large":
		if chosen.Size < 1 || chosen.Size > mostMegabytes {
			return nil, fmt.Errorf("a large sample can be from 1 to %d MB", mostMegabytes)
		}
		one.name, one.size = fmt.Sprintf("large %d MB.%s", chosen.Size, chosen.Ending), int64(chosen.Size)<<20
	case "awkward":
		one.name = "Crème brûlée & a friend's (final) #2, 100% 見本 " + strings.Repeat("very ", 12) + "long." + chosen.Ending
	default:
		return nil, errors.New("there is no such sample")
	}
	files := []sampleFile{one}
	if chosen.Kind == "several" || w.Folder {
		at := slices.IndexFunc(w.Types, func(one SampleType) bool { return one.Ending == chosen.Ending })
		for i := 1; i < 3; i++ {
			// Of other types too, if it takes any.
			ending := chosen.Ending
			if at >= 0 {
				ending = w.Types[(at+i)%len(w.Types)].Ending
			}
			files = append(files, sampleFile{fmt.Sprintf("sample %d.%s", i+1, ending), ending, 0})
		}
	}
	return files, nil
}

// make writes what was chosen, and returns where the files are, or the folder if that is wanted.
func (s *samples) make(wants Wants, chosen Sample) ([]string, error) {
	files, err := wants.plan(chosen)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	about := fmt.Sprint(wants.Folder, files)
	if paths := s.ready[about]; paths != nil {
		return paths, nil
	}
	if s.ready == nil {
		s.ready = map[string][]string{}
		_ = os.RemoveAll(s.folder) // What an app that didn't quit in order left.
	}
	s.last++
	folder := filepath.Join(s.folder, strconv.Itoa(s.last), "sample folder")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return nil, fmt.Errorf("making a sample: %w", err)
	}
	var paths []string
	for _, wanted := range files {
		path := filepath.Join(folder, wanted.name)
		if err := write(path, wanted.ending, wanted.size); err != nil {
			_ = os.RemoveAll(folder)
			return nil, fmt.Errorf("making a sample: %w", err)
		}
		paths = append(paths, path)
	}
	if wants.Folder {
		paths = []string{folder}
	}
	s.ready[about] = paths
	return paths, nil
}

// clear removes them all, if any were made.
func (s *samples) clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ready != nil {
		_ = os.RemoveAll(s.folder)
		s.ready = nil
	}
}

func write(path, ending string, size int64) (err error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	if size < 0 {
		return nil
	}
	content := []byte("This is a sample. Only its name is right.\n")
	if at := slices.IndexFunc(known, func(one madeOf) bool { return one.Ending == ending && one.make != nil }); at >= 0 {
		content = known[at].make()
	}
	if _, err := file.Write(content); err != nil {
		return err
	}
	// What reads a picture stops at its end, and what reads text passes over room at its own.
	room := bytes.Repeat([]byte(" "), 1<<20)
	for left := size - int64(len(content)); left > 0; left -= int64(len(room)) {
		if _, err := file.Write(room[:min(left, int64(len(room)))]); err != nil {
			return err
		}
	}
	return nil
}

func text(words string) func() []byte { return func() []byte { return []byte(words) } }

func inMemory(how func(io.Writer) error) []byte {
	var all bytes.Buffer
	_ = how(&all) // Nothing goes wrong while writing to memory.
	return all.Bytes()
}

// drawn is a picture of three panes, 1200 by 800.
func drawn() image.Image {
	picture := image.NewRGBA(image.Rect(0, 0, 1200, 800))
	fill := func(area image.Rectangle, of color.Color) {
		draw.Draw(picture, area, image.NewUniform(of), image.Point{}, draw.Src)
	}
	fill(picture.Bounds(), color.RGBA{0xf4, 0xec, 0xdc, 0xff})
	fill(image.Rect(150, 250, 350, 650), color.RGBA{0x5b, 0xa3, 0xb8, 0xff})
	fill(image.Rect(410, 150, 710, 700), color.RGBA{0xc4, 0x00, 0x5f, 0xff})
	fill(image.Rect(770, 200, 1050, 600), color.RGBA{0x5b, 0xa3, 0xb8, 0xff})
	return picture
}

// zipped returns a ZIP of files, given as names and contents by turns.
func zipped(files ...string) []byte {
	return inMemory(func(w io.Writer) error {
		all := zip.NewWriter(w)
		for i := 0; i+1 < len(files); i += 2 {
			one, err := all.Create(files[i])
			if err != nil {
				return err
			}
			if _, err := io.WriteString(one, files[i+1]); err != nil {
				return err
			}
		}
		return all.Close()
	})
}

// pdf is one page that says what it is.
func pdf() []byte {
	words := "BT /F1 24 Tf 72 720 Td (This is a sample.) Tj ET"
	parts := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(words), words),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}
	var all bytes.Buffer
	all.WriteString("%PDF-1.4\n")
	table := "0000000000 65535 f \n"
	for i, part := range parts {
		table += fmt.Sprintf("%010d 00000 n \n", all.Len())
		fmt.Fprintf(&all, "%d 0 obj\n%s\nendobj\n", i+1, part)
	}
	start := all.Len()
	fmt.Fprintf(&all, "xref\n0 %d\n%strailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(parts)+1, table, len(parts)+1, start)
	return all.Bytes()
}

// wav is half a second of silence.
func wav() []byte {
	const rate, length = 8000, 4000
	all := []byte("RIFF")
	all = binary.LittleEndian.AppendUint32(all, 36+length)
	all = append(all, "WAVEfmt "...)
	all = binary.LittleEndian.AppendUint32(all, 16)
	for _, half := range []uint16{1, 1} { // Plain samples, of one channel.
		all = binary.LittleEndian.AppendUint16(all, half)
	}
	all = binary.LittleEndian.AppendUint32(all, rate)
	all = binary.LittleEndian.AppendUint32(all, rate)
	all = binary.LittleEndian.AppendUint16(all, 1)
	all = binary.LittleEndian.AppendUint16(all, 8)
	all = append(all, "data"...)
	all = binary.LittleEndian.AppendUint32(all, length)
	return append(all, bytes.Repeat([]byte{128}, length)...)
}
