package shapes

import "testing"

func TestTriangleMeasurements(t *testing.T) {
	triangle := Triangle{SideA: 3, SideB: 4, SideC: 5}

	if triangle.Perimeter() != 12 {
		t.Fatalf("expected perimeter 12, got %.2f", triangle.Perimeter())
	}
	if triangle.Area() < 5.999 || triangle.Area() > 6.001 {
		t.Fatalf("expected area 6, got %.2f", triangle.Area())
	}
}
