// src/App.js
import React, { useState, useEffect } from 'react';
import './App.css';

const API_BASE_URL = 'http://localhost:8080/api';

function App() {
  const [courses, setCourses] = useState([]);
  const [students, setStudents] = useState([]);
  const [selectedStudent, setSelectedStudent] = useState('-- 查看所有课程 --');
  const [selectedStudentId, setSelectedStudentId] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    fetchCourses();
    fetchStudents();
  }, []);

  useEffect(() => {
    if (selectedStudentId) {
      fetchStudentCourses(selectedStudentId);
    } else {
      fetchCourses();
    }
  }, [selectedStudentId]);

  const fetchCourses = async () => {
    try {
      setLoading(true);
      const response = await fetch(`${API_BASE_URL}/courses`);
      if (!response.ok) throw new Error('Failed to fetch courses');
      const data = await response.json();
      setCourses(data || []);
    } catch (err) {
      setError(err.message);
      setCourses([]);
    } finally {
      setLoading(false);
    }
  };

  const fetchStudents = async () => {
    try {
      const response = await fetch(`${API_BASE_URL}/students`);
      if (!response.ok) throw new Error('Failed to fetch students');
      const data = await response.json();
      setStudents(data || []);
    } catch (err) {
      console.error('Failed to fetch students:', err);
      setStudents([]);
    }
  };

  const fetchStudentCourses = async (studentId) => {
    try {
      setLoading(true);
      const response = await fetch(`${API_BASE_URL}/students/${studentId}/courses`);
      if (!response.ok) throw new Error('Failed to fetch student courses');
      const data = await response.json();
      setCourses(data || []);
    } catch (err) {
      setError(err.message);
      setCourses([]);
    } finally {
      setLoading(false);
    }
  };

  const handleStudentChange = (e) => {
    const value = e.target.value;
    setSelectedStudent(value);
    
    if (value === '-- 查看所有课程 --') {
      setSelectedStudentId(null);
    } else {
      const student = students.find(s => s.name === value);
      setSelectedStudentId(student ? student.id : null);
    }
  };

  const handleReset = () => {
    setSelectedStudent('-- 查看所有课程 --');
    setSelectedStudentId(null);
  };

  const CourseCard = ({ course }) => (
    <div className="course-card">
      <h3 className="course-id">{course.course_code}</h3>
      <p className="course-title">{course.course_name}</p>
    </div>
  );

  if (loading) return <div className="loading">加载中...</div>;
  if (error) return <div className="error">错误: {error}</div>;

  return (
    <div className="app">
      {/* Header */}
      <header className="header">
        <h1>R1C选课平台</h1>
      </header>

      {/* Main Content */}
      <main className="main-content">
        {/* Search Filter Section */}
        <div className="search-section">
          <div className="filter-container">
            <label htmlFor="student-select">选择学生：</label>
            <select 
              id="student-select"
              value={selectedStudent}
              onChange={handleStudentChange}
              className="student-select"
            >
              <option>-- 查看所有课程 --</option>
              {students.map((student) => (
                <option key={student.id} value={student.name}>
                  {student.name}
                </option>
              ))}
            </select>
            <button onClick={handleReset} className="reset-button">
              重置
            </button>
          </div>
        </div>

        {/* Course Section Header */}
        <div className="section-header">
          <h2>{selectedStudentId ? `${selectedStudent} 的选课信息` : '所有课程'}</h2>
        </div>

        {/* Course Count */}
        <div className="course-count">
          <p>共选择了 <strong>{courses.length}</strong> 门课程</p>
        </div>

        {/* Course Grid */}
        <div className="course-grid">
          {courses.map((course) => (
            <CourseCard key={course.id} course={course} />
          ))}
        </div>
      </main>
    </div>
  );
}

export default App;